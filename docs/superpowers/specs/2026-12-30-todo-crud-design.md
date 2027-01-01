# Todo CRUD: list, get, update, delete

Date: 2026-12-30. Branch: `feature/todo-crud`.

Changed after review, 2027-01-01: parameters are bound with Fiber's binder and the validator; a `null` PATCH member is treated as absent; `limit` has no leading zero; pagination is page-based (`page`, `limit`, `total`) and the sort direction is a separate `order` parameter; simplified: Fiber binding with typed members, one validation-error type, PATCH JSON only, no Transactor. 0019 is the current contract.

## Intent

Slice 2 of the backend (0013): the rest of the todo API next to the existing `POST /api/v1/todos`. The owner wants the CRUD done before the web app starts, so the web app has a real API to build on; authentication and email verification come after the web app. This slice also settles the list API contract that CLAUDE.md lists as an open topic. Every list endpoint in every project copied from this repository will follow it, so the contract is recorded as a decision.

## Goals

- `GET /api/v1/todos` (list), `GET /api/v1/todos/{todoId}`, `PATCH /api/v1/todos/{todoId}`, `DELETE /api/v1/todos/{todoId}`, following the conventions already recorded (layers 0007, one file per use case 0008, errors 0009, bodies 0010, deadlines 0011, data 0012, tests 0016).
- The list contract below, recorded in a new decision record.
- OpenAPI regenerated with the new endpoints.

## Non-goals

- Authentication, ownership and `users` (slice 3). Every todo is visible to every caller until then.
- ETag and `If-Match`; last write wins.
- A total count, field selection, embedding, full-text search.
- The web app.

## Anti-goals

- Business logic in Go for completing a todo: the owner wants the database to set `completed_at`; no `if` in Go decides it (decision 9 below).
- A list that silently ignores a misspelt parameter, or a cursor that silently returns the wrong page.
- Sorting by a column without an index, or building SQL from a client-supplied string.

## The decisions

Owner-approved on 2026-12-30 (the owner added sorting and decided item 9); items marked *my call* were settled while writing this design.

1. **Endpoints:** `GET /api/v1/todos`, `GET /api/v1/todos/{todoId}`, `PATCH /api/v1/todos/{todoId}`, `DELETE /api/v1/todos/{todoId}`. Get and PATCH answer 200 with the full todo (the existing `Response` shape); DELETE answers 204 with no body.
2. **Pagination:** keyset (cursor). Query parameters `limit` and `cursor`. `limit` is 20 when absent and at most 100: a larger value is lowered to 100; a value below 1 or not an integer is a 400. `cursor` is opaque to clients.
3. **Envelope:** `{"items": [...], "nextCursor": "<string>" | null}`. `items` is never null (an empty page is `[]`); `nextCursor` is `null` on the last page. No total count. The repository fetches `limit + 1` rows to know whether a next page exists.
4. **Sorting:** query parameter `sort`, one of `createdAt`, `-createdAt`, `title`, `-title` (`-` means descending). Default `-createdAt` (newest first). Every sort has `id` as its tiebreaker in the same direction: `ORDER BY created_at DESC, id DESC`, `ORDER BY title ASC, id ASC`, and so on. *My call:* `createdAt` and `title` only, because both are `NOT NULL`; `completed_at` is nullable, which keyset row comparison cannot page over; `updatedAt` changes on every update, which makes pages skip or repeat todos while a client pages.
   - **Title order (owner, 2026-12-30):** the `title` column uses the ICU collation `und-x-icu` (Unicode root order, language-neutral), set on the column, so the index, `ORDER BY` and the cursor's row comparison all follow it in every environment. Measured on `postgres:18-alpine`: the default collation gives `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`; `und-x-icu` gives `apple < banana < Çay < istanbul < İzmir < ılık < Zebra`; `tr-x-icu` gives `apple < banana < Çay < ılık < istanbul < İzmir < Zebra`. A project whose users are mainly Turkish switches the column to `tr-x-icu` with one migration (recorded in 0012).
5. **Filter:** query parameter `completed`, `true` or `false`. Absent means all todos.
6. **Cursor:** base64url (no padding) of a small JSON object holding the format version, the sort, the filter, and the last item's sort value and id. A cursor is checked strictly against the request (*my call*, the AIP-158 model, safe to relax later): the client sends the same `sort` and `completed` with every `cursor`, an absent `sort` meaning `-createdAt` and an absent `completed` meaning all todos. A cursor that decodes but whose sort or filter differs from the request's answers 400 `/problems/invalid-cursor`, with no `errors` member. A cursor that cannot be decoded is a parameter error (`{"parameter": "cursor", "code": "invalid"}`, decision 7). No encryption: the cursor carries nothing secret, and a cursor never grants access (it will not carry the user once ownership exists).
7. **Query and path parameter errors:** 400 `/problems/invalid-parameters` with `errors: [{"parameter": "<name>", "code": "<code>"}]`, codes `invalid` (a value that cannot be used) and `unknown` (a parameter the endpoint does not define, so `?complted=true` is not silently ignored). A `todoId` that is not a UUID is a 400 with `{"parameter": "todoId", "code": "invalid"}`. All parameter errors of one request are reported together, sorted by parameter name. *My calls:*
   - the rule covers every endpoint under `/api/v1`, `POST /api/v1/todos` included: an endpoint without query parameters rejects any;
   - an empty value (`?cursor=`, `?completed=`) and a repeated parameter (`?sort=title&sort=-title`) are `invalid`, never treated as absent;
   - order of checks: the `RequireJSON` 415 comes first, because it is group middleware; inside the handler, path and query parameters first (400 `invalid-parameters`); only when they are all valid is a cursor compared with the request (400 `invalid-cursor`); only then is a body read (400, 422).
8. **PATCH:** JSON merge patch (RFC 7396). Accepted media types: `application/merge-patch+json` and `application/json`, same semantics; anything else is a 415 that carries `Accept-Patch: application/merge-patch+json, application/json`. Writable members: `title` and `completed`. An absent member is left unchanged; `null` on either is a 422 `{"pointer": "#/<member>", "code": "required"}`, since neither can be cleared. `title` is validated like on create (`required`, `notblank`, `nocontrol`, `max=200`, trimmed). Unknown or read-only members (`id`, `createdAt`) are a 422 `unknown`, as on create. An empty object `{}` is valid. The body limit (1 MiB) and the other body rules of 0010 apply.
9. **Completing a todo:** `PATCH {"completed": true}` and `{"completed": false}`. The repository's single UPDATE statement sets the columns; Go passes the values on and decides nothing:
   - `title = coalesce(<title>, title)`
   - `completed_at = CASE WHEN <completed> IS NULL THEN completed_at WHEN <completed> THEN coalesce(completed_at, now()) ELSE NULL END` (completing an already completed todo keeps its first completion time — *my call*)
   - `updated_at = now()` on every PATCH, `{}` included (*my call*: the database decides, no special case in Go)
   - `RETURNING` the columns, as on create (0012).
10. **DELETE:** removes the row (hard delete). 204; a missing todo is a 404.
11. **Not found:** a get, update or delete of a todo that does not exist is a 404 `/problems/not-found`, title `The resource was not found.` (*my call*). The core reports it with a sentinel error, `ports.ErrNotFound`, which the repositories return and the problem mapper maps (0009); unknown routes keep their current `about:blank` 404.
12. **Nulls:** responses always contain every member; a member without a value is `null`; arrays are never `null`. The todo response has no nullable member today; `nextCursor` is the first.
13. **Concurrency:** none in this slice (no ETag, no `If-Match`); last write wins.
14. **Order of work:** after this slice comes the web app; authentication and email verification follow it. Recorded in 0013.

## The how

### Core (`internal/core`)

- `ports.TodoRepository` gains `Get(ctx, id string) (entities.Todo, error)`, `List(ctx, query todo.ListQuery)`-style method returning a page, `Update(ctx, id string, patch ...) (entities.Todo, error)` and `Delete(ctx, id string) error`; `ports.ErrNotFound` is declared next to the interface. The exact types for the list query, the page, the position after which a page starts and the patch are the builder's call, with these constraints: they live in the core, they carry the sort as a small closed type (not a raw string), the filter as an optional bool, the limit as an int already clamped, and the patch as two optional values (`title`, `completed`).
- One file per use case in `internal/core/services/todo` (0008): `get.go`, `list.go`, `update.go`, `delete.go`, each with its `_test.go`. The service trims the title on update the same way create does (`entities.Todo.WithTitle`).

### HTTP (`internal/adapters/http/todo`)

- `router.go` registers the four routes; the handlers stay in `handler.go` and the DTOs in `dto.go` (0007).
- Query parameters are parsed and validated in the adapter; unknown parameters are detected by comparing the request's query keys with the endpoint's allowed set. The cursor is encoded and decoded in the adapter, so the core never sees the string.
- `problem.FieldError` gains `parameter` (omitted when empty, like `pointer` becomes): a body error has `pointer`, a parameter error has `parameter`. New problem types: `/problems/invalid-parameters` (400, title `The request parameters are not valid.`), `/problems/invalid-cursor` (400, title `The cursor is not valid for this request.`), `/problems/not-found` (404) — titles are *my call*.
- `RequireJSON` (0010) accepts `application/merge-patch+json` on PATCH, and its 415 on PATCH carries `Accept-Patch`.
- swag annotations on every new handler; `make generate` updates `api/`.

### Database (`internal/adapters/database`)

- A goose migration (`make migration name=index_todos`) sets `todos.title` to `COLLATE "und-x-icu"` and adds two indexes: `(created_at, id)` and `(title, id)`. Its Down migration drops the indexes and restores the default collation.
- The repository builds the list query from a closed set of SQL fragments chosen by the sort value — the `ORDER BY` and the row comparison `(created_at, id) < ($n, $m)` (or `>` for ascending) — never from client text. Columns are listed (0012); times are normalised to UTC in the mapper.
- `pgx.ErrNoRows` (get, update) and zero affected rows (delete) become `ports.ErrNotFound`.

### Tests (0016)

- Core: one test file per use case with the repository mocked.
- HTTP: one test file per endpoint (`list_test.go`, `get_test.go`, `update_test.go`, `delete_test.go`) with the service mocked, covering every decision above: limit default, lowering and rejection; each sort value and an invalid one; the `completed` filter; unknown parameters; a malformed, foreign-sort and foreign-filter cursor; `nextCursor` present and `null`; PATCH media types, `null` members, unknown members, title validation, `{}`; 404s; the malformed `todoId`.
- Repository (integration): paging through every sort across several pages with ties on `title` and on `created_at`, without a todo skipped or repeated; the filter; the UPDATE's `CASE` (complete, complete again keeps the time, uncomplete, absent leaves it); `updated_at` moving; not found for get, update and delete.

### Records

- A new decision record, `0019-list-api-contract.md`: decisions 2–7 and 12 as the contract for every list endpoint, plus PATCH (8) and not-found (11) as the contract for updates and lookups. CLAUDE.md: its index line, and the list-API item leaves the open topics.
- `0009` (errors): parameter errors, the new problem types, `ports.ErrNotFound`.
- `0010` (bodies): the merge-patch media type and `Accept-Patch`.
- `0013` (scope): the new order of work (decision 14).
- `0012` (data): the keyset pattern and sort indexes; text columns that are sorted get an explicit ICU collation (`und-x-icu` by default, `tr-x-icu` for a Turkish-first project); column updates such as `completed_at` are computed in the UPDATE statement.

## Verification

- The done gate of 0017: `make fmt`, `make lint`, `make test`, `make build`, `make generate` clean, govulncheck, and a smoke test with `make dev` that creates a few todos, pages through them with each sort, filters, completes one, uncompletes it, gets it and deletes it.

## Left to the builder

- The exact Go types and names in the core for the list query, page, position and patch, within the constraints above.
- How the merge-patch DTO tells "absent" from `null` (the research note `docs/research/2026-12-27-api-design` §3 has a pattern).
- How the cursor JSON is laid out beyond the fields listed, and how the adapter collects parameter errors.
- Whether `RequireJSON` checks the method or the route for the merge-patch type.
