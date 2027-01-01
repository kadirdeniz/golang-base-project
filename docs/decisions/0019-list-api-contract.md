# 0019. List API contract

Status: accepted, 2026-12-31; page-based pagination and a separate `order`, after the owner's reviews of PR #9, 2027-01-01; simplified the same day: Fiber binding with typed members, one validation-error type, PATCH JSON only, no Transactor.

The contract for every list endpoint under `/api/v1`, and for every lookup, update and delete of a single resource, in this repository and in the projects copied from it. The todo endpoints are the example. Errors follow 0009, bodies 0010, data 0012.

## Decision

- A list takes these query parameters, bound by Fiber into a struct with typed members and `validate` tags (`c.Bind().WithoutAutoHandling().Query(&q)`, which runs the app's validator); the handler applies the defaults after binding:

  | Parameter | Values | Default |
  | --- | --- | --- |
  | `page` | an integer from 1 to 1,000,000 (`omitempty,min=1,max=1000000`) | 1 |
  | `limit` | an integer from 1 to 100 (`omitempty,min=1,max=100`) | 20 |
  | `sort` | `createdAt` or `title` | `createdAt` |
  | `order` | `asc` or `desc` | `desc` for `createdAt`, `asc` for `title` |
  | `completed` | a boolean, parsed by Fiber (`strconv.ParseBool`) | every todo |

- A `0` for `page` or `limit` counts as absent. Unknown parameters are ignored; a repeated one takes the value Fiber binds. An invalid value, one that fails its rule (`limit=101`, `sort=bad`) or cannot be parsed (`page=abc`), is a 422 `/problems/validation-error` with `{"parameter": "<name>", "code": "invalid"}` (0009).
- The answer is 200 with `{"items": [...], "page": 2, "limit": 20, "total": 57}`: each item has the shape of the single-resource response, `items` is never `null`, `page` and `limit` are the values applied, and `total` counts the resources that match the filter. A page past the last answers `"items": []` with the real `total`.
- Every sort ends with `id` in the same direction (`ORDER BY created_at DESC, id DESC`). `title` sorts by the column's ICU collation, `und-x-icu`, in the index and in every environment (0012).
- The page and `total` are two statements on the pool (0012); a write between them can make `total` differ by the rows written.
- Responses contain every member. A member without a value is `null`, never left out: a pointer tagged `extensions:"nullable"`. Arrays and booleans are never `null`.
- A single resource: `GET` answers 200 with it, `PATCH` 200 (0010), `DELETE` 204 with no body. The handler parses the id with `uuid.Parse` and passes it on in canonical form (lower case, hyphenated), so any form `uuid.Parse` reads (upper case, `urn:uuid:`, braces, no hyphens) finds the same row. An id it cannot parse, or that no row has, is a 404 `/problems/not-found`; the id is checked before a body is read. The last write wins: there is no ETag yet.

## Why

- Page numbers: the owner chose them on 2027-01-01 for their simplicity. A client keeps a number, can jump to any page and counts pages from `total`; the server has no cursor to encode, check or version. The cost is accepted for this application: items added or deleted while a client pages can move between pages, so one is shown twice or skipped; a deep page costs an `OFFSET` scan; every page costs a `count(*)`. A list that grows large or changes fast needs keyset pagination, as a new contract for that list.
- Fiber's binder and the validator as they are: the owner found the stricter rules (unknown, empty and repeated parameters rejected) and their own layer more code than they are worth.
- `id` as the tiebreaker makes the order total, so a page boundary inside a tie never repeats or skips a row while nothing changes. One direction for both columns lets one `(<column>, id)` index serve both orders.
- A malformed id names no resource, so it answers like an id that has none. The canonical form is what PostgreSQL's `uuid` column always accepts: `uuid.Validate` let `urn:uuid:` through, which PostgreSQL rejects with a 500.
- The bound on `page`: `(page - 1) * limit` overflows an `int` for a page near the largest one, and a wrapped offset answered 500 or the wrong page. With `limit` at most 100, a million pages keeps the offset far inside the range and is more than a page-numbered list is used for.

## Where it lives

- `internal/adapters/http/todo/` (`dto.go`, `handler.go`), `internal/adapters/http/validation/validation.go`, `internal/adapters/http/problem/problem.go`, `internal/core/ports/todo.go`, `internal/adapters/database/todo/repository.go`, `internal/adapters/database/migrations/20261230210551_index_todos.sql`.
- Open, listed in CLAUDE.md: whether the OpenAPI marks response members `required`; the OpenAPI 3.1 null form `type: [T, "null"]` once swag can write it; ETag and `If-Match`.
