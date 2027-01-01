# 0019. List API contract

Status: accepted, 2026-12-31; parameters bound with Fiber's binder and the validator, a path id passed on as sent, `limit` without a leading zero or a sign, and a `null` PATCH member treated as absent, after the owner's review of PR #9, 2027-01-01.

This record is the contract for every list endpoint under `/api/v1`, and for every lookup, update and delete of a single resource, in this repository and in every project copied from it. The todo endpoints are its canonical example. Errors follow 0009, bodies 0010, data 0012.

## Decision

### Lists

- Every list endpoint is paginated from its first release, with keyset (cursor) pagination. There is no offset pagination and no `page` parameter.
- A list endpoint has these query parameters and no others:
  - `limit`, the page size;
  - `cursor`, the `nextCursor` of the previous page;
  - `sort`, when the list can be sorted;
  - one named parameter per filter (`completed` for todos).
- `limit`:
  - absent: 20;
  - a positive integer written in ASCII digits without a leading zero or a sign, from 1 to 100: used as it is;
  - such an integer larger than 100, also one too large for a Go `int`: lowered to 100;
  - `0`, a leading zero (`05`; changed 2027-01-01, it was read as 5), a sign (`-1`, `+1`; `+1` was read as 1 before 2027-01-01), a value that is not an integer (`1.5`, `abc`), an empty value or a repeated parameter: `invalid`.
  - The validator checks it with `omitempty,number,startsnotwith=0`; the handler then parses it with `strconv.Atoi`, and a range error (too large for an `int`) means 100.
  - The OpenAPI documents `minimum: 1`, `maximum: 100` and `default: 20`. Clients should not send more than 100; the server is lenient and lowers it.
  - `limit` is not part of the cursor, so a client may change it from one page to the next.
- `sort`:
  - One value from the endpoint's closed list: a response member's camelCase name for ascending, or the name with a leading `-` for descending. One member per request; no comma lists. Any other value is `invalid`.
  - Only a member whose column is `NOT NULL` and indexed together with `id` is sortable (0012). A column that every update changes (`updated_at`) is not.
  - Todos: `createdAt`, `-createdAt`, `title`, `-title`. The default is `-createdAt` (newest first).
  - Every sort has `id` as its tiebreaker in the same direction: `-createdAt` is `ORDER BY created_at DESC, id DESC`, `title` is `ORDER BY title ASC, id ASC`, and so on.
  - A sorted text column carries an ICU collation on the column (0012), so `title` orders the same in the index, in `ORDER BY`, in the cursor's row comparison and in every environment.
- Filters:
  - One named query parameter per filterable member. Filters are combined with AND; an absent filter means no filter.
  - A boolean filter is exactly `true` or `false`, in lower case. `TRUE`, `1`, `yes` and an empty value are `invalid`.
  - Todos: `completed=true` lists the completed todos, `completed=false` the open ones.
- The answer is 200 with the envelope `{"items": [...], "nextCursor": "<string>" | null}`:
  - each item has the shape of the single-resource response;
  - `items` is never `null`: an empty page is `[]`;
  - `nextCursor` is `null` on the last page. Clients detect the end only by it, never by counting items;
  - there is no total count, and no pagination in a `Link` header.
- The repository fetches `limit + 1` rows. When it gets more than `limit`, it drops the extra row and returns the position of the last item it keeps (that item's id and its sort value); the handler encodes that position as `nextCursor`. Otherwise the page has no next position, and `nextCursor` is `null`.

### Cursor

- The cursor is opaque to clients. They send `nextCursor` back verbatim as `cursor`, together with the same `sort` and filters.
- Its content is a JSON object with these members:
  - `v`: the format version, 1;
  - `sort`: the sort in its wire form (`-createdAt`);
  - the filters, named like their parameters (`completed`), omitted when the request had none;
  - `id`: the last item's id, a canonical lower-case UUID;
  - only the sort's own value, named like the member: `createdAt` (RFC 3339 with the stored fraction of a second) for the two `createdAt` sorts, `title` for the two `title` sorts.
  - Example: `{"v":1,"sort":"-createdAt","completed":true,"id":"01940000-0000-7000-8000-00000000abcd","createdAt":"2026-12-27T10:00:00.123456Z"}`.
- It is marshalled with json/v2 and encoded as base64url without padding (`base64.RawURLEncoding`), so it goes into a query string without escaping. It is decoded with unknown members rejected.
- It is neither encrypted nor signed. It never grants access: every request checks access again, and once resources have owners, the user is never part of a cursor. It carries the last item's sort value in clear: base64 is not encryption, so a column whose values must not appear in URLs, proxy logs or browser history is not sortable without sealing the cursor.
- A cursor is the parameter error `{"parameter": "cursor", "code": "invalid"}` when:
  - it is empty, or is not base64url without padding;
  - it does not decode into the cursor's layout: it is not JSON, has an unknown member, or a member of the wrong type;
  - its version is not 1, or it has none;
  - its `id` is not a canonical lower-case UUID;
  - its `sort` is not one of the endpoint's sorts;
  - it lacks its sort's value: no `createdAt` for a `createdAt` sort, an empty or absent `title` for a `title` sort; its `title` has a control character.
- A cursor that passes these checks but whose sort or filters differ from the request's is a 400 `/problems/invalid-cursor`, title `The cursor is not valid for this request.`, with no `errors` member. The comparison is strict: an absent `sort` means the default (`-createdAt`), an absent filter means no filter, and both must equal the cursor's. A cursor issued for `?sort=title` and sent without `sort` is therefore `invalid-cursor`, and so is a cursor issued for `?completed=true` and sent without `completed`.

### Query and path parameters

- Every endpoint under `/api/v1` checks its query parameters, also an endpoint that defines none (`POST /api/v1/todos`, and `GET`, `PATCH` and `DELETE /api/v1/todos/{todoId}`): such an endpoint rejects any query parameter.
- A parameter error answers 400 `/problems/invalid-parameters`, title `The request parameters are not valid.`, with `errors: [{"parameter": "<name>", "code": "<code>"}]` (0009). The codes:
  - `unknown`: a query parameter the endpoint does not define, such as `?complted=true`. A query parameter named like a path parameter (`?todoId=...`) is `unknown` too. An empty key (`?=1`) is reported as `{"code": "unknown"}`, with no `parameter` member.
  - `invalid`: a value the endpoint cannot use; an empty value (`?cursor=`, `?completed=`); a repeated parameter (`?sort=title&sort=-title`), even when both values are equal. An empty or repeated parameter is never treated as absent.
- All the parameter errors of one request are reported together, one per parameter, sorted by parameter name. When one parameter has two faults, the first code recorded wins: an unknown, repeated or empty parameter is recorded while the query keys are scanned, before the binder and the validator check any value. So `GET /api/v1/todos/not-a-uuid?todoId=1` reports `todoId` once, as `unknown`.
- A path id is a UUID in the canonical hyphenated form (8-4-4-4-12 hexadecimal digits), in any case, checked with the validator's `uuid` rule. The handler passes it on as sent (changed 2027-01-01; it was lower-cased before). Every other form (without hyphens, in braces, with `urn:uuid:`) and every value that is not a UUID is `invalid`, under the route's parameter name: `{"parameter": "todoId", "code": "invalid"}`. A well-formed id without a resource is a 404 (below).

### Order of checks

1. `RequireJSON` is group middleware, so its 415 for a body of another media type comes first (0010).
2. Inside the handler: the path and query parameters, 400 `invalid-parameters`.
3. Only when they are all valid is a cursor compared with the request: 400 `invalid-cursor`.
4. Only then is a body read: 400 `malformed-body`, 422 `validation-error`.
5. Then the service runs: 404 `not-found`, 503 `request-timeout`, 500 `internal-error`.

So `PATCH /api/v1/todos/not-a-uuid` with an invalid body answers 400 for `todoId`, never 422.

### Nulls

- Resource and list responses always contain every member. A member without a value is `null`; arrays and booleans are never `null`. Their DTOs carry no `omitempty` or `omitzero`.
- problem+json answers are not resource responses: they keep their optional members as 0009 defines them. `errors` is left out when there are none (`invalid-cursor`, `not-found`), and an `errors` item leaves out the unused `pointer` or `parameter`. That is why `problem.Details` and `problem.FieldError` keep `omitempty`.
- A nullable member is a pointer whose struct tag carries `extensions:"nullable"`, so the OpenAPI marks it `nullable: true`. `nextCursor` is the first nullable member; every later one uses the same tag.

### Lookups, updates and deletes

- `GET /<collection>/{id}` answers 200 with the full resource, in the shape of the create response.
- `PATCH /<collection>/{id}` takes a JSON merge patch (RFC 7396):
  - The media types are `application/merge-patch+json` and `application/json`, with the same semantics. Any other is a 415 with `Accept-Patch: application/merge-patch+json, application/json` (0010).
  - The body is a JSON object. `null`, an array or a string is a 422 `{"pointer": "#", "code": "invalid"}`.
  - An absent member is left unchanged.
  - A member sent as `null` is treated like an absent member: it is left unchanged, so `{"title": null}` answers 200 with the title kept (changed 2027-01-01; it was a 422 `required` before). Neither writable todo member (`title`, `completed`) can be cleared, so ignoring a `null` loses nothing.
  - A member with a value follows its create rules. Todo `title`: `required,notblank,nocontrol,max=200`, trimmed by the service. Todo `completed`: a boolean.
  - Unknown and read-only members (`id`, `createdAt`) are a 422 `unknown`, as on create.
  - `{}` is valid.
  - The answer is 200 with the full resource.
  - The body limit (1 MiB) and the other body rules of 0010 apply.
  - Columns derived from the patch (`completed_at`) and `updated_at` are computed in the UPDATE statement, never in Go (0012). `{}` also moves `updatedAt`. Completing a completed todo keeps its first completion time; `"completed": false` clears it.
  - There is no ETag and no `If-Match` yet: the last write wins.
- `DELETE /<collection>/{id}` removes the row (a hard delete) and answers 204 with no body.
- A lookup, update or delete of a resource that does not exist answers 404 `/problems/not-found`, title `The resource was not found.` (0009). Unknown routes keep their `about:blank` 404.

### How a list endpoint is built

The todo list is the example to copy. Each layer keeps to its own part.

- **Core** (`internal/core/ports`):
  - The list query carries the sort as a small closed type (`TodoSort`, an `int` enumeration), each filter as an optional value (`Completed *bool`), the limit as an `int` the HTTP layer has already clamped, and the position after which the page starts (`After *TodoPosition`: the id and the sort values).
  - The page carries the items and the next position (`Next *TodoPosition`, `nil` on the last page).
  - The core never sees the cursor string. The service passes the query through.
  - `ports.ErrNotFound` sits next to the repository interfaces; repositories return it.
- **HTTP** (`internal/adapters/http/<group>`):
  - The handler declares what it accepts as structs in `dto.go`, with `validate` rules, and Fiber binds them:
    - a path struct with `uri` tags named like the route's parameters;
    - a query struct with `query` tags, every member a `string`, so that a value of the wrong kind is a validator error like any other and every error of a request comes back in one pass:

      ```go
      type todoPath struct {
          ID string `uri:"todoId" validate:"uuid"`
      }

      type listQuery struct {
          Limit     string `query:"limit" validate:"omitempty,number,startsnotwith=0"`
          Sort      string `query:"sort" validate:"omitempty,oneof=createdAt -createdAt title -title"`
          Completed string `query:"completed" validate:"omitempty,oneof=true false"`
          Cursor    string `query:"cursor"`
      }
      ```

  - `params.Bind(c, &path, &query)` takes a pointer to each struct, or `nil` for one the endpoint does not have (a `nil` query means the endpoint defines no query parameter). It adds what Fiber and the validator do not do for this contract:
    - it scans the query keys once: a key that is not a `query` tag of the query struct is `unknown`; a key given twice and an empty value are `invalid`. Fiber's query binder ignores unknown keys and keeps one value of a repeated key, and `omitempty` would take an empty value for an absent one, so this scan comes first;
    - it binds and validates the path with `c.Bind().WithoutAutoHandling().URI` and the query with `.Query`, which run the app's `StructValidator`;
    - it turns a `validation.Errors` into one `invalid` per field, named by the field's `uri` or `query` tag (the validator names a field by its `json`, else its `query`, else its `uri` tag), and a `*fiber.BindError` into `invalid` for its `Field`. A binder failure that names no field (a key with an unmatched bracket, `?sort[=x`) is already reported as `unknown` by the scan, so it adds `{"code": "invalid"}` only when nothing else was recorded. No binder or validator error becomes anything but a parameter error;
    - it keeps one error per parameter, the first recorded winning, and returns `params.Errors` sorted by parameter, empty when there is none.
  - `Errors.Add(parameter, code)` adds an error unless the parameter already has one; `Errors.Err()` returns `nil` when there is none, otherwise the sorted errors.
  - An endpoint without parameters calls `params.Bind(c, nil, nil)` and returns `Err()` before it binds a body; one with a path id calls `params.Bind(c, &path, nil)`.
  - The list handler binds, then decodes the cursor and adds `errs.Add("cursor", "invalid")` when it cannot, so a bad cursor is reported with the other parameter errors, then returns `errs.Err()`; only then does it compare the cursor with the request and run the service.
  - `dto.go` maps each wire sort to the core's sort type and each filter value to its Go value with a map, and holds the cursor's payload struct, with `omitzero` on the filters and the sort values. The struct has two checks: `valid()` right after decoding (the parameter error rules above), and `matches(sort, filters)` against the request.
  - `valid()` holds each sort value to its column's transport rules (0010), so a hand-edited cursor never reaches PostgreSQL with a value it rejects.
  - `params.DecodeCursor` and `params.EncodeCursor` do the base64url and JSON work. A mismatch returns `params.ErrCursorMismatch`, which the problem mapper answers as `invalid-cursor`.
  - The response DTO is below. `Items` is built with `make([]Response, 0, n)`, so it is never `null`.

    ```go
    type ListResponse struct {
        Items      []Response `json:"items"`
        NextCursor *string    `json:"nextCursor" extensions:"nullable"`
    }
    ```

  - The swag annotations document `limit` with `minimum(1) maximum(100) default(20)`, `sort` with `Enums(...)` and `default(...)`, each filter, and the 400.
- **PATCH DTO**:
  - Each member is a plain Go pointer: `Title *string` with `validate:"omitnil,notblank,nocontrol,max=200"` (the create rules behind `omitnil`) and `Completed *bool`. json/v2 leaves an absent member `nil` and sets a `null` one to `nil`, so both leave the member unchanged.
  - The request type implements `UnmarshalJSONFrom` itself to reject a top-level `null`, and decodes everything else through a defined type without methods (`type updateRequest UpdateRequest`), so the decoder's options (unknown members rejected) still apply. An array or a string already fails in the decoder.
  - The handler binds with `c.Bind().WithoutAutoHandling().JSON(&req)` (0010), which runs the app's `StructValidator`; `toInput` passes the pointers to the core's `UpdateInput` as they are.
  - The OpenAPI documents the body under `application/json` only (`@Accept json`). The operation's `@Description` says that `application/merge-patch+json` is accepted with the same semantics.
- **Repository** (`internal/adapters/database/<entity>`):
  - The list query is built from constant SQL fragments keyed by the sort: the `ORDER BY` and the row comparison `(created_at, id) < (@value, @id)` (`>` for an ascending sort), and one condition per filter value (`completed_at IS NOT NULL`). Client text never reaches the SQL.
  - It uses `pgx.NamedArgs`, lists its columns, fetches `limit + 1` rows and returns times in UTC (0012).
  - It returns an error, and never panics, for a limit below 1 or an unknown sort.
  - `pgx.ErrNoRows` (get, update) and zero affected rows (delete) become `ports.ErrNotFound`.
- **Tests** (0016):
  - One HTTP test file per endpoint. The list's covers the limit's default, lowering and rejection; each sort and an invalid one; each filter; unknown, empty and repeated parameters; every malformed cursor above; a cursor for another sort and for another filter; `nextCursor` present and `null`; and the next request accepting a returned cursor. Every endpoint's test file has the row `"rejects a query parameter it does not define"`, because each handler calls `params.Bind` itself. `params` has its own tests for `Bind`, `Errors.Add`, `Errors.Err` and the cursors.
  - The repository's integration tests page through every sort across several pages, with ties on the sort value, and compare the result with an `ORDER BY ... , id` oracle, so no row is skipped or repeated.

## Why

- **Pagination from the first release:** adding it to an existing list later breaks its clients (AIP-158, Microsoft Graph).
- **Keyset, not offset:** offset skips or repeats rows when rows change between two pages, and gets slow on large tables. Offset is better only when clients must jump to page N, which no screen here needs.
- **`limit`:** AIP-158 coerces a page size above the maximum down to it, and rejects a negative one. A value too large for an `int` is still an integer larger than 100, so it is lowered too. The OpenAPI keeps `maximum: 100` because clients should not send more; a strict generated validator that refuses 101 costs nothing.
- **The envelope:** an object rather than a bare array lets a list gain members later (Zalando, Azure). One array name, `items`, lets one generic `Page<T>` type serve every TypeScript client. A total count is expensive and hard to remove once clients depend on it (Zalando, Azure). `nextCursor` is `null` rather than omitted because of the null policy.
- **Nulls:** every member present, with `null` for no value, gives a generated TypeScript client a stable `T | null` shape. swag v2 rc6 cannot write the OpenAPI 3.1 form `type: [string, "null"]`; `extensions:"nullable"` writes `nullable: true`, the OpenAPI 3.0 keyword, which is the closest it can do. One tag for every nullable member keeps them alike and easy to change when swag can.
- **Sortable columns and the tiebreaker:** keyset row comparison stops at the first null pair, so a nullable column (`completed_at`) cannot be paged over. `id` makes the order total, so ties on the sort value never skip or repeat an item, and the same direction on both columns lets one row comparison use one index. Paging never skips or repeats an item whose sort value stays the same; an item whose sort value changes while a client pages (a renamed todo under `title`) can be skipped or seen twice. `updated_at` changes on every update, so it is not sortable.
- **The collation on the column:** the index, `ORDER BY` and the row comparison must use the same order, or pages skip and repeat items. Setting the collation on the column makes all three agree in every environment. Measured on `postgres:18-alpine`: the default collation gives `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`; `und-x-icu` gives `apple < banana < Çay < istanbul < İzmir < ılık < Zebra` (0012).
- **The strict cursor:** AIP-158 asks for an error when a request's arguments differ from those the page token was issued for. Otherwise a cursor for one sort or filter silently returns a page of another, which the design forbids. Strict now can be relaxed later without breaking clients; the reverse would break them.
- **The cursor's content:** the version lets the layout change later. The sort and the filters make the strict check possible. Only the sort's own value keeps the cursor short and decodes back to exactly the position the repository returned. A cursor without its sort's value would page from a zero value and silently return a wrong page, and an id that is not a UUID would reach PostgreSQL's `uuid` column and answer 500, so both are `invalid`. Base64url without padding is URL-safe, so `nextCursor` goes into the next request as it is.
- **No encryption:** the research suggested sealing the cursor with AES-GCM, but the cursor grants nothing and carries only a sort value of a column that is sortable because it may appear in a URL (base64 is not encryption): a hand-edited cursor can only ask for a page the caller may see anyway. A key would add configuration and rotation for no gain.
- **Parameter errors:** a body that parses but fails validation is a 422 (0009); an invalid query or path parameter is a 400 (Azure: "DO validate all query parameter and request header values and fail the operation with 400-Bad Request"). An unknown parameter is an error so that a typo such as `?complted=true` does not silently return every todo (Azure: "DO return an error if the client specifies any parameter not supported by the service"); endpoints without parameters follow the same rule, so the rule has no exceptions. An empty or repeated value is `invalid` so that the server never guesses what the client meant. One error per parameter, sorted by name, makes every answer deterministic.
- **Binding with Fiber and the validator:** the owner asked, reviewing PR #9 on 2027-01-01, for parameters to be declared and checked the way a body is, with struct tags and the validator, instead of a hand-written parser. `params` keeps only what the contract needs beyond Fiber's binders: the unknown, repeated and empty keys they let through, the translation of their errors into parameter errors, and one error per parameter.
- **`limit` without a leading zero or a sign:** `number` accepts ASCII digits only and `startsnotwith=0` rejects `0` and every leading zero, so together they accept exactly the positive integers in the form the API writes them. `05` and `+1` were accepted before only because `strconv.Atoi` reads them.
- **Canonical path ids:** only the hyphenated form, the one the API returns, is accepted. UUIDs are case-insensitive on input (RFC 9562), so the case is ignored. The id is passed on as sent: PostgreSQL's `uuid` type compares values, not text, so an upper-case id finds the same row, and the response carries the id in the lower case the database returns. A value that is not a UUID would reach PostgreSQL's `uuid` column and answer 500. It is the client's mistake, so it is a parameter error like any other, not the 404 the research suggested.
- **The order of checks:** the parameters name the resource and are cheap to check, so a body is read only for a valid target, and a client fixes its URL first. `RequireJSON` stays group middleware, the one place for the media-type rule; a media-type check in every handler would cost a check per route for little gain. The cost: a request with both a wrong media type and a bad parameter gets 415, not 400.
- **PATCH:** merge patch needs no field mask for camelCase JSON clients, and `application/json` is accepted alike because generated TypeScript clients send it by default. A `null` member is treated as absent because neither writable todo member can be cleared, so ignoring a `null` loses nothing, and the DTO stays plain Go pointers that Fiber's binder validates. The owner chose this on 2027-01-01, reviewing PR #9, over the three-state `patch.Field[T]` that told `null` from absent only to reject it. A pointer cannot tell `null` from absent, so a member that can be cleared will need another type; that is decided when a resource gets one. Under RFC 7396 a body that is not an object would replace the whole resource, which an update does not offer; json/v2 decoded a top-level `null` into an empty patch, a successful write, so the request type rejects it. swag v2 rc6 attaches a body schema only to `application/json` and renders any other media type as `{type: string}`, a wrong contract, so the merge-patch type is described in words.
- **Computed columns in the UPDATE:** the owner wants the database to decide completion, so no `if` in Go decides it, and one statement leaves no gap between reading and writing a todo.
- **Not found:** its own type lets clients tell a missing resource from a missing route (`about:blank`). A sentinel in the ports keeps HTTP out of the core.
- **The repository:** constant fragments keyed by a closed sort type keep client text out of the SQL. A repository returns an error for impossible input because the HTTP layer will not be its only caller.

Sources: the design `docs/superpowers/specs/2026-12-30-todo-crud-design.md` (its decisions 2–12) and the research note `docs/research/2026-12-27-api-design/README.md` (§3–6, §10).

## Where it lives

- `internal/adapters/http/params/params.go` (`Bind`, parameter errors, cursors), `internal/adapters/http/validation/validation.go` (field names from the `json`, `query` and `uri` tags), `internal/adapters/http/todo/` (`handler.go`, `dto.go` with the path, query and body structs, `router.go` and one test file per endpoint), `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/requirejson.go`.
- `internal/core/ports/todo.go`, `internal/adapters/database/todo/repository.go`, `internal/adapters/database/migrations/20261230210551_index_todos.sql`.
- Open, listed in CLAUDE.md: the OpenAPI 3.1 form `type: [T, "null"]` once swag can write it (Later steps, the future of Wire and swag v2); whether the OpenAPI marks response members `required`, since today a generated client types every member as optional (Open topics, to decide with the web app); ETag and `If-Match` for lost updates (Open topics).
