# 0019. List API contract

Status: accepted, 2026-12-31; parameters bound with Fiber's binder and the validator, a path id passed on as sent, `limit` without a leading zero or a sign, and a `null` PATCH member treated as absent, after the owner's review of PR #9, 2027-01-01; page-based pagination (`page`, `limit`, `total`) and a separate `order` parameter in place of the cursor and the `-` sorts, after the owner's second review of PR #9, 2027-01-01.

This record is the contract for every list endpoint under `/api/v1`, and for every lookup, update and delete of a single resource, in this repository and in every project copied from it. The todo endpoints are its canonical example. Errors follow 0009, bodies 0010, data 0012.

## Decision

### Lists

- Every list endpoint is paginated from its first release, by page number: `page` and `limit`, answered with the `total` (changed 2027-01-01; it was keyset pagination with a `cursor` and `nextCursor`).
- A list endpoint has these query parameters and no others:
  - `page`, the page number;
  - `limit`, the page size;
  - `sort` and `order`, when the list can be sorted;
  - one named parameter per filter (`completed` for todos).
- `page`:
  - absent: 1;
  - a positive integer written in ASCII digits without a leading zero or a sign: used as it is, also when it lies past the last page;
  - such an integer too large for a Go `int`: `invalid` (unlike `limit`, it is not lowered);
  - `0`, a leading zero (`05`), a sign (`-1`, `+1`), a value that is not an integer (`1.5`, `abc`), an empty value or a repeated parameter: `invalid`.
  - The validator checks it with `omitempty,number,startsnotwith=0`, as `limit`; the handler then parses it with `strconv.Atoi`, and a range error (too large for an `int`) adds `{"parameter": "page", "code": "invalid"}` to the other parameter errors of the request.
  - The OpenAPI documents `minimum: 1` and `default: 1`.
- `limit`:
  - absent: 20;
  - a positive integer written in ASCII digits without a leading zero or a sign, from 1 to 100: used as it is;
  - such an integer larger than 100, also one too large for a Go `int`: lowered to 100;
  - `0`, a leading zero (`05`; changed 2027-01-01, it was read as 5), a sign (`-1`, `+1`; `+1` was read as 1 before 2027-01-01), a value that is not an integer (`1.5`, `abc`), an empty value or a repeated parameter: `invalid`.
  - The validator checks it with `omitempty,number,startsnotwith=0`; the handler then parses it with `strconv.Atoi`, and a range error (too large for an `int`) means 100.
  - The OpenAPI documents `minimum: 1`, `maximum: 100` and `default: 20`. Clients should not send more than 100; the server is lenient and lowers it.
  - A client may change `limit` from one page to the next; a page always starts after `(page - 1) * limit` items.
- `sort`:
  - One value from the endpoint's closed list: a response member's camelCase name. One member per request; no comma lists and no leading `-` (changed 2027-01-01: `-createdAt` and `-title` were the descending sorts, and are now `invalid`). Any other value is `invalid`.
  - Only a member whose column is `NOT NULL` and indexed together with `id` is sortable (0012). A column that every update changes (`updated_at`) is not.
  - Todos: `createdAt`, `title`. The default is `createdAt`.
  - A sorted text column carries an ICU collation on the column (0012), so `title` orders the same in the index, in `ORDER BY` and in every environment.
- `order`:
  - `asc` or `desc`, in lower case. Any other value (`ASC`, `up`, `-`) is `invalid`.
  - Absent: the sort's own default direction, one per sort in the endpoint's sort table. Todos: `createdAt` is `desc` (newest first) and `title` is `asc` (A to Z), so an absent `sort` and `order` lists the newest todos first. An `order` without a `sort` applies to the default sort.
  - Every sort has `id` as its tiebreaker in the same direction: `createdAt` with `desc` is `ORDER BY created_at DESC, id DESC`, `title` with `asc` is `ORDER BY title ASC, id ASC`, and so on.
- Filters:
  - One named query parameter per filterable member. Filters are combined with AND; an absent filter means no filter.
  - A boolean filter is exactly `true` or `false`, in lower case. `TRUE`, `1`, `yes` and an empty value are `invalid`.
  - Todos: `completed=true` lists the completed todos, `completed=false` the open ones.
- The answer is 200 with the envelope `{"items": [...], "page": 2, "limit": 20, "total": 57}`:
  - each item has the shape of the single-resource response;
  - `items` is never `null`: an empty page is `[]`;
  - `page` is the requested page; `limit` is the limit applied, after lowering; `total` is the number of resources that match the filters, on every page;
  - a page past the last one answers 200 with `"items": []` and the real `total`, never 404;
  - clients compute further pages from `total` and `limit` (the last page is `ceil(total / limit)`); there is no next-page member and no pagination in a `Link` header.
- The repository runs two statements: the page, `ORDER BY <column> <dir>, id <dir> LIMIT @limit OFFSET @offset` with `offset = (page - 1) * limit`, and `SELECT count(*)` with the same filter (0012).
- Known trade-off: when resources are added or deleted while a client pages, an item can move to a neighbouring page, so it is shown twice or skipped. The page and the count are two statements, so a write between them can also make `total` disagree with the pages by that write. A deep page costs an `OFFSET` scan of every row before it. This is accepted for this application (Why, below).

### Query and path parameters

- Every endpoint under `/api/v1` checks its query parameters, also an endpoint that defines none (`POST /api/v1/todos`, and `GET`, `PATCH` and `DELETE /api/v1/todos/{todoId}`): such an endpoint rejects any query parameter.
- A parameter error answers 400 `/problems/invalid-parameters`, title `The request parameters are not valid.`, with `errors: [{"parameter": "<name>", "code": "<code>"}]` (0009). The codes:
  - `unknown`: a query parameter the endpoint does not define, such as `?complted=true`. A query parameter named like a path parameter (`?todoId=...`) is `unknown` too. An empty key (`?=1`) is reported as `{"code": "unknown"}`, with no `parameter` member.
  - `invalid`: a value the endpoint cannot use; an empty value (`?page=`, `?completed=`); a repeated parameter (`?sort=title&sort=createdAt`), even when both values are equal. An empty or repeated parameter is never treated as absent.
- All the parameter errors of one request are reported together, one per parameter, sorted by parameter name. When one parameter has two faults, the first code recorded wins: an unknown, repeated or empty parameter is recorded while the query keys are scanned, before the binder and the validator check any value. So `GET /api/v1/todos/not-a-uuid?todoId=1` reports `todoId` once, as `unknown`.
- A path id is a UUID in the canonical hyphenated form (8-4-4-4-12 hexadecimal digits), in any case, checked with the validator's `uuid` rule. The handler passes it on as sent (changed 2027-01-01; it was lower-cased before). Every other form (without hyphens, in braces, with `urn:uuid:`) and every value that is not a UUID is `invalid`, under the route's parameter name: `{"parameter": "todoId", "code": "invalid"}`. A well-formed id without a resource is a 404 (below).

### Order of checks

1. `RequireJSON` is group middleware, so its 415 for a body of another media type comes first (0010).
2. Inside the handler: the path and query parameters, 400 `invalid-parameters`.
3. Only when they are all valid is a body read: 400 `malformed-body`, 422 `validation-error`.
4. Then the service runs: 404 `not-found`, 503 `request-timeout`, 500 `internal-error`.

So `PATCH /api/v1/todos/not-a-uuid` with an invalid body answers 400 for `todoId`, never 422.

### Nulls

- Resource and list responses always contain every member. A member without a value is `null`; arrays and booleans are never `null`. Their DTOs carry no `omitempty` or `omitzero`.
- problem+json answers are not resource responses: they keep their optional members as 0009 defines them. `errors` is left out when there are none (`not-found`, `request-timeout`), and an `errors` item leaves out the unused `pointer` or `parameter`. That is why `problem.Details` and `problem.FieldError` keep `omitempty`.
- A nullable member is a pointer whose struct tag carries `extensions:"nullable"`, so the OpenAPI marks it `nullable: true`. No response member is nullable today (changed 2027-01-01: `nextCursor` was the only one); the first one to come uses this tag, and every later one the same.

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
  - The list query carries the sort field as a small closed type (`TodoSortField`, an `int` enumeration: `TodoSortCreatedAt`, `TodoSortTitle`), the direction as `SortOrder` (`SortAscending`, `SortDescending`), which every resource shares, each filter as an optional value (`Completed *bool`), and the page and the limit as `int`s the HTTP layer has already checked (`Page` at least 1, `Limit` from 1 to 100). The zero value of `SortOrder` is not a default: the HTTP layer always sets the order, from `order` or from the sort's default.
  - The page carries the items and the total: `TodoPage{Items []entities.Todo; Total int}`.
  - The service passes the query through.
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
          Page      string `query:"page" validate:"omitempty,number,startsnotwith=0"`
          Limit     string `query:"limit" validate:"omitempty,number,startsnotwith=0"`
          Sort      string `query:"sort" validate:"omitempty,oneof=createdAt title"`
          Order     string `query:"order" validate:"omitempty,oneof=asc desc"`
          Completed string `query:"completed" validate:"omitempty,oneof=true false"`
      }
      ```

  - `params.Bind(c, &path, &query)` takes a pointer to each struct, or `nil` for one the endpoint does not have (a `nil` query means the endpoint defines no query parameter). It adds what Fiber and the validator do not do for this contract:
    - it scans the query keys once: a key that is not a `query` tag of the query struct is `unknown`; a key given twice and an empty value are `invalid`. Fiber's query binder ignores unknown keys and keeps one value of a repeated key, and `omitempty` would take an empty value for an absent one, so this scan comes first;
    - it binds and validates the path with `c.Bind().WithoutAutoHandling().URI` and the query with `.Query`, which run the app's `StructValidator`;
    - it turns a `validation.Errors` into one `invalid` per field, named by the field's `uri` or `query` tag (the validator names a field by its `json`, else its `query`, else its `uri` tag), and a `*fiber.BindError` into `invalid` for its `Field`. A binder failure that names no field (a key with an unmatched bracket, `?sort[=x`) is already reported as `unknown` by the scan, so it adds `{"code": "invalid"}` only when nothing else was recorded. No binder or validator error becomes anything but a parameter error;
    - it keeps one error per parameter, the first recorded winning, and returns `params.Errors` sorted by parameter, empty when there is none.
  - `Errors.Add(parameter, code)` adds an error unless the parameter already has one; `Errors.Err()` returns `nil` when there is none, otherwise the sorted errors.
  - An endpoint without parameters calls `params.Bind(c, nil, nil)` and returns `Err()` before it binds a body; one with a path id calls `params.Bind(c, &path, nil)`.
  - The list handler binds, then parses `page` and adds `errs.Add("page", "invalid")` when it is too large for an `int`, so that error is reported with the other parameter errors, then returns `errs.Err()`; only then does it build the core query and run the service.
  - `dto.go` maps each wire sort to the core's sort field and its default direction (`listSorts`), each `order` value to a `ports.SortOrder` (`listOrders`) and each filter value to its Go value (`completionFilters`), with maps. It fills in the defaults and lowers `limit` to 100.
  - The response DTO is below. `Items` is built with `make([]Response, 0, n)`, so it is never `null`; `Page` and `Limit` come from the core query, so they are the values applied; `Total` comes from the page.

    ```go
    type ListResponse struct {
        Items []Response `json:"items"`
        Page  int        `json:"page"`
        Limit int        `json:"limit"`
        Total int        `json:"total"`
    }
    ```

  - The swag annotations document `page` with `minimum(1) default(1)`, `limit` with `minimum(1) maximum(100) default(20)`, `sort` with `Enums(...)` and `default(...)`, `order` with `Enums(asc,desc)` and its per-sort default in the description, each filter, and the 400.
- **PATCH DTO**:
  - Each member is a plain Go pointer: `Title *string` with `validate:"omitnil,notblank,nocontrol,max=200"` (the create rules behind `omitnil`) and `Completed *bool`. json/v2 leaves an absent member `nil` and sets a `null` one to `nil`, so both leave the member unchanged.
  - The request type implements `UnmarshalJSONFrom` itself to reject a top-level `null`, and decodes everything else through a defined type without methods (`type updateRequest UpdateRequest`), so the decoder's options (unknown members rejected) still apply. An array or a string already fails in the decoder.
  - The handler binds with `c.Bind().WithoutAutoHandling().JSON(&req)` (0010), which runs the app's `StructValidator`; `toInput` passes the pointers to the core's `UpdateInput` as they are.
  - The OpenAPI documents the body under `application/json` only (`@Accept json`). The operation's `@Description` says that `application/merge-patch+json` is accepted with the same semantics.
- **Repository** (`internal/adapters/database/<entity>`):
  - The list query is built from constant SQL fragments: the `ORDER BY` from a table keyed by the sort field and the order (`created_at DESC, id DESC`), and one condition per filter value (`completed_at IS NOT NULL`), shared by both statements. Client text never reaches the SQL; the limit and the offset are bound with `pgx.NamedArgs`.
  - It runs the page `SELECT` with `LIMIT @limit OFFSET @offset` and then `SELECT count(*)` with the same `WHERE`, both on `database.Conn`, lists its columns and returns times in UTC (0012).
  - The offset is `(page - 1) * limit`, computed in `int64` and saturated at its largest value, so a page far past the end never overflows; PostgreSQL then returns no rows.
  - It returns an error, and never panics, for a page or a limit below 1, an unknown sort field or an unknown order.
  - `pgx.ErrNoRows` (get, update) and zero affected rows (delete) become `ports.ErrNotFound`.
- **Tests** (0016):
  - One HTTP test file per endpoint. The list's covers the defaults (page 1, limit 20, `createdAt` descending); each sort's default order and an explicit `order` for each sort; pages accepted, too large for an `int` and otherwise invalid; the limit's lowering and rejection, and the limit applied in the response; an unknown sort and an unknown order; each filter; unknown (`cursor` among them), empty and repeated parameters; every error of a request together and sorted; and the exact response with `page`, `limit`, `total`, also `items: []` for a page past the last. Every endpoint's test file has the row `"rejects a query parameter it does not define"`, because each handler calls `params.Bind` itself. `params` has its own tests for `Bind`, `Errors.Add` and `Errors.Err`.
  - The repository's integration tests seed ties on the sort values and Turkish and mixed-case titles. For every sort field, order and filter, with limits 1, 2 and 4, they fetch pages from 1 until a page is empty and compare them with an independent `ORDER BY ..., id` oracle query cut into pages of `limit`, and `total` with the oracle's count on every page. A page past the last, also one whose offset would overflow, answers no items (an empty, non-`nil` slice) and the real total.

## Why

- **Pagination from the first release:** adding it to an existing list later breaks its clients (AIP-158, Microsoft Graph).
- **Page numbers, not a cursor:** the owner chose page-based pagination on 2027-01-01, reviewing PR #9, for its simplicity. A client keeps a page number instead of an opaque token, can jump to any page and shows the number of pages from `total`; the server has no cursor format to version, validate and compare with the request. The cost is known and accepted for this application: an item moves to a neighbouring page when items are added or deleted while a client pages (shown twice or skipped), a deep page costs an `OFFSET` scan, and every page costs a `count(*)`. The research recommended keyset pagination because of these costs; a list that grows large or changes fast would need it, and that is a new contract for that list.
- **A page too large for an `int` is `invalid`:** a `limit` above 100 has an obvious meaning, as many as allowed, so it is lowered; a page number too large for an `int` has none, and lowering it would be a guess. A page that fits but lies past the last page is not an error: the client may have read `total` before items were deleted, and an empty page with the real `total` tells it where the list ends now.
- **A default order per sort:** newest first is the useful order for a time and A to Z for a name, so each sort carries its own default and a client sends `order` only to reverse it. One `sort` member and a separate `order` read plainly in a URL and in generated clients, where a leading `-` did not.
- **`limit`:** AIP-158 coerces a page size above the maximum down to it, and rejects a negative one. A value too large for an `int` is still an integer larger than 100, so it is lowered too. The OpenAPI keeps `maximum: 100` because clients should not send more; a strict generated validator that refuses 101 costs nothing.
- **The envelope:** an object rather than a bare array lets a list gain members later (Zalando, Azure). One array name, `items`, lets one generic `Page<T>` type serve every TypeScript client. `page` and `limit` echo the values applied, so a client that sent none, or a `limit` above 100, sees what it got. `total` is what page numbers need to show the number of pages; the research advised against a total for cursor lists, because a count is expensive and hard to remove once clients depend on it (Zalando, Azure), and the owner accepted that cost with page-based pagination.
- **Nulls:** every member present, with `null` for no value, gives a generated TypeScript client a stable `T | null` shape. swag v2 rc6 cannot write the OpenAPI 3.1 form `type: [string, "null"]`; `extensions:"nullable"` writes `nullable: true`, the OpenAPI 3.0 keyword, which is the closest it can do. One tag for every nullable member keeps them alike and easy to change when swag can.
- **Sortable columns and the tiebreaker:** `id` makes the order total, so items with the same sort value come in the same order on every request, and a page boundary inside a tie never repeats or skips one while nothing changes. The same direction on both columns lets one `(<column>, id)` index serve the sort both ways. An item whose sort value changes while a client pages (a renamed todo under `title`) can be skipped or seen twice, like an added or deleted one. `updated_at` changes on every update, so it is not sortable. A sortable column stays `NOT NULL`: where nulls sort (`NULLS FIRST` or `LAST`) is not settled, so a nullable column (`completed_at`) becomes sortable only together with that rule.
- **The collation on the column:** the column's collation decides the order of `ORDER BY title`, and the `(title, id)` index serves that sort only when it has the same collation. Setting it on the column makes both agree, and every environment order titles alike, whatever collation its cluster was created with. Measured on `postgres:18-alpine`: the default collation gives `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`; `und-x-icu` gives `apple < banana < Çay < istanbul < İzmir < ılık < Zebra` (0012).
- **Parameter errors:** a body that parses but fails validation is a 422 (0009); an invalid query or path parameter is a 400 (Azure: "DO validate all query parameter and request header values and fail the operation with 400-Bad Request"). An unknown parameter is an error so that a typo such as `?complted=true` does not silently return every todo (Azure: "DO return an error if the client specifies any parameter not supported by the service"); endpoints without parameters follow the same rule, so the rule has no exceptions. An empty or repeated value is `invalid` so that the server never guesses what the client meant. One error per parameter, sorted by name, makes every answer deterministic.
- **Binding with Fiber and the validator:** the owner asked, reviewing PR #9 on 2027-01-01, for parameters to be declared and checked the way a body is, with struct tags and the validator, instead of a hand-written parser. `params` keeps only what the contract needs beyond Fiber's binders: the unknown, repeated and empty keys they let through, the translation of their errors into parameter errors, and one error per parameter.
- **`limit` and `page` without a leading zero or a sign:** `number` accepts ASCII digits only and `startsnotwith=0` rejects `0` and every leading zero, so together they accept exactly the positive integers in the form the API writes them. `05` and `+1` were accepted before as a `limit` only because `strconv.Atoi` reads them.
- **Canonical path ids:** only the hyphenated form, the one the API returns, is accepted. UUIDs are case-insensitive on input (RFC 9562), so the case is ignored. The id is passed on as sent: PostgreSQL's `uuid` type compares values, not text, so an upper-case id finds the same row, and the response carries the id in the lower case the database returns. A value that is not a UUID would reach PostgreSQL's `uuid` column and answer 500. It is the client's mistake, so it is a parameter error like any other, not the 404 the research suggested.
- **The order of checks:** the parameters name the resource and are cheap to check, so a body is read only for a valid target, and a client fixes its URL first. `RequireJSON` stays group middleware, the one place for the media-type rule; a media-type check in every handler would cost a check per route for little gain. The cost: a request with both a wrong media type and a bad parameter gets 415, not 400.
- **PATCH:** merge patch needs no field mask for camelCase JSON clients, and `application/json` is accepted alike because generated TypeScript clients send it by default. A `null` member is treated as absent because neither writable todo member can be cleared, so ignoring a `null` loses nothing, and the DTO stays plain Go pointers that Fiber's binder validates. The owner chose this on 2027-01-01, reviewing PR #9, over the three-state `patch.Field[T]` that told `null` from absent only to reject it. A pointer cannot tell `null` from absent, so a member that can be cleared will need another type; that is decided when a resource gets one. Under RFC 7396 a body that is not an object would replace the whole resource, which an update does not offer; json/v2 decoded a top-level `null` into an empty patch, a successful write, so the request type rejects it. swag v2 rc6 attaches a body schema only to `application/json` and renders any other media type as `{type: string}`, a wrong contract, so the merge-patch type is described in words.
- **Computed columns in the UPDATE:** the owner wants the database to decide completion, so no `if` in Go decides it, and one statement leaves no gap between reading and writing a todo.
- **Not found:** its own type lets clients tell a missing resource from a missing route (`about:blank`). A sentinel in the ports keeps HTTP out of the core.
- **The repository:** constant fragments keyed by closed sort field and order types keep client text out of the SQL. A repository returns an error for impossible input because the HTTP layer will not be its only caller. The offset saturates because `(page - 1) * limit` overflows `int64` for a valid page near the largest `int`, and a wrapped, negative offset is a PostgreSQL error (`OFFSET must not be negative`), which would answer 500 to a valid request.

Sources: the design `docs/superpowers/specs/2026-12-30-todo-crud-design.md` (its decisions 2–12), the research note `docs/research/2026-12-27-api-design/README.md` (§3–6, §10), and the owner's two reviews of PR #9 on 2027-01-01. The design and the research describe the cursor contract this record replaced; this record is the current contract.

## Where it lives

- `internal/adapters/http/params/params.go` (`Bind`, parameter errors), `internal/adapters/http/validation/validation.go` (field names from the `json`, `query` and `uri` tags), `internal/adapters/http/todo/` (`handler.go`, `dto.go` with the path, query and body structs, `router.go` and one test file per endpoint), `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/requirejson.go`.
- `internal/core/ports/todo.go`, `internal/adapters/database/todo/repository.go`, `internal/adapters/database/migrations/20261230210551_index_todos.sql`.
- Open, listed in CLAUDE.md: the OpenAPI 3.1 form `type: [T, "null"]` once swag can write it (Later steps, the future of Wire and swag v2); whether the OpenAPI marks response members `required`, since today a generated client types every member as optional (Open topics, to decide with the web app); ETag and `If-Match` for lost updates (Open topics).
