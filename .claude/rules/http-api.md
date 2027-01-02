---
paths:
  - "internal/adapters/http/**"
  - "api/**"
---

## Errors

- Answer every error as `application/problem+json` with `type`, `title` (English), `status`, `requestId` (the `X-Request-ID` response header) and, for validation, `errors`.
- Let handlers return errors unchanged. The problem mapper (`internal/adapters/http/problem`) writes every answer.
- Localise in clients from `type` and each error's `code`; titles are for developers.
- An item of `errors` has at most one of `pointer` and `parameter`; omit the unused one.
  - A body member is `{pointer: "#/<field>", code}`, where code is `required`, `invalid`, `too_long` or `unknown`. The pointer `#` is the whole body.
  - A query parameter is `{parameter: "<name>", code: "invalid"}`, whether its value fails a rule or cannot be parsed.

## Problem types

- `/problems/validation-error`, 422: a body member or a query parameter that is not valid, with `errors`.
- `/problems/malformed-body`, 400: a body that is not valid JSON.
- `/problems/not-found`, 404, title `The resource was not found.`: a resource that does not exist and an id that is not a UUID. Repositories and handlers return `ports.ErrNotFound`, and the mapper's `known` table maps it.
- `/problems/request-timeout`, 503: the request deadline passed (see backend.md).
- `/problems/internal-error`, 500: unknown errors and panics, without details.
- `about:blank` with the HTTP status text: every other Fiber error (404 for an unknown route, 405, 413, 415, ...).
- Give a domain error a client may see its own `/problems/<kebab-case>` type in the mapper's `known` table.

## Request bodies

- Require `application/json` on a request that carries a body under `/api/v1`, PATCH included. Anything else answers 415 (the `RequireJSON` middleware on the group).
- Bind with `c.Bind().WithoutAutoHandling().Body(&req)` and never read `c.Body()`, so the problem mapper sees every bind error.
- Use `encoding/json/v2` for decoding (`RejectUnknownMembers`) and encoding.
  - An unknown member answers 422 with code `unknown` at its pointer.
  - A wrong type answers 422 with code `invalid` at its pointer.
  - Only a syntax error answers 400 malformed-body.
- Keep the body limit at 1 MiB, with `StreamRequestBody`, so an oversized body answers a 413 problem with `requestId`. A route that needs more raises its own limit.
- Carry the transport rules in DTO validation tags: `required`, `notblank`, `nocontrol` (no control characters; PostgreSQL text cannot store the NUL character), `max=N` (counts characters, not bytes).
- Make a PATCH body hold the members to change, each a pointer in the DTO.
  - An absent or `null` member leaves its field unchanged; a member with a value follows its create rules.
  - `{}` and a `null` body change only `updatedAt`; an array or a string is a 422 at `#`.

## Responses

- Use camelCase JSON.
- Answer a create with 201, the full resource and a `Location` header built from the matched route (`c.Route().Path + "/" + id`).
- Answer a get and an update with 200 and the full resource, and a delete with 204 and no body.
- Put every member in a resource or list response. A member without a value is `null`, never left out: a pointer tagged `extensions:"nullable"`. Arrays and booleans are never `null`.
- Mark every response member required in the OpenAPI with `binding:"required"`.
- Answer 404, never 403, for a resource the caller may not see (with ownership, after auth).

## Single resources

- Parse the id with `uuid.Parse` and pass on `id.String()`, the canonical form.
- Answer an id that cannot be parsed, or that no row has, with a 404 `/problems/not-found`.
- Check the id before reading a body.
- The last write wins. There is no ETag or `If-Match` yet.

## Lists

- The todo endpoints are the example. `page`, `limit` and the response shape hold for every list; the `sort` values, their default orders and the filters are per resource.
- Take these query parameters, bound by Fiber into a struct with typed members and `validate` tags (`c.Bind().WithoutAutoHandling().Query(&q)`, which runs the app's validator). Apply the defaults in the handler after binding.

  | Parameter | Values | Default |
  | --- | --- | --- |
  | `page` | an integer from 1 to 1,000,000 (`omitempty,min=1,max=1000000`) | 1 |
  | `limit` | an integer from 1 to 100 (`omitempty,min=1,max=100`) | 20 |
  | `sort` | `createdAt` or `title` | `createdAt` |
  | `order` | `asc` or `desc` | `desc` for `createdAt`, `asc` for `title` |
  | `completed` | a boolean, as Fiber parses it | every todo |

- Count a `0` for `page` or `limit` as absent.
- Ignore unknown parameters. A repeated one takes the value Fiber binds.
- Answer an invalid value, one that fails its rule (`limit=101`, `sort=bad`) or cannot be parsed (`page=abc`), with a 422 `/problems/validation-error` and `{"parameter": "<name>", "code": "invalid"}`.
- Answer a query Fiber cannot parse at all (an unmatched `[`, as in `?foo[=1`) with a 422 whose item has only `code`.
- Answer 200 with `{"items": [...], "page": 2, "limit": 20, "total": 57}`.
  - Each item has the shape of the single-resource response, and `items` is never `null`.
  - `page` and `limit` are the values applied, and `total` counts the resources that match the filter.
  - A page past the last answers `"items": []` with the real `total`.
- Sort as data.md says: every sort ends with `id` in the same direction, and `title` sorts by the column's ICU collation.
- Accept that the page and `total` are two statements on the pool, so a write between them can make `total` differ by the rows written.

## Why

- Form, multipart and XML bodies bypass the unknown-member rejection, a NUL character becomes a 500, and a type mismatch reported as malformed JSON misleads clients. The JSON-only rule, `nocontrol` and the 422 mapping close these.
- PATCH takes the one media type every other body takes, the one generated TypeScript clients send, so it needs no rule of its own.
- A `null` PATCH member counts as absent because neither writable todo member can be cleared, so ignoring it loses nothing and the DTO stays plain pointers. A member that can be cleared needs a type that tells `null` from absent, which is added when a resource gets one.
- A parameter is not a place in the body, so its item names it with `parameter` instead of a JSON pointer. One type for body and query keeps one error shape for everything a client sent.
- A missing resource gets its own type so clients can tell it from a missing route. A sentinel in the ports keeps HTTP out of the core.
- A malformed id names no resource, so it answers like an id that has none. PostgreSQL's `uuid` input rejects forms `uuid.Parse` reads (`urn:uuid:`), so the handler passes the canonical form.
- Page numbers are simple: a client keeps a number, can jump to any page and counts pages from `total`, and the server has no cursor to encode, check or version. The cost is accepted: items added or deleted while a client pages can move between pages, so one is shown twice or skipped, a deep page costs an `OFFSET` scan, and every page costs a `count(*)`. A list that grows large or changes fast needs keyset pagination, as a new contract for that list.
- Fiber's binder and the validator are used as they are. Rejecting unknown, empty and repeated parameters would need a layer of our own that is more code than it is worth.
- The bound on `page` keeps `(page - 1) * limit` well inside the `int` range.
- Response members are required in the OpenAPI so the generated web types have no optional members to check.
- `binding:"required"` rather than `validate:"required"` on response members: swag v2 rc6 reads both tags for `required` (`IsRequired` in `field_parserv3.go`). Nothing in the application reads `binding`: Fiber validates with `validate` through the app's validator. So the tag cannot change validation, and it does not claim a rule a response never runs (`validate:"required"` would reject a `false` `completed`).

## Where it lives

- `internal/adapters/http/server.go`, `internal/adapters/http/middleware/requirejson.go`, `internal/adapters/http/problem/problem.go`, `internal/adapters/http/validation/validation.go`, `internal/core/ports/todo.go` (`ErrNotFound`).
- `internal/adapters/http/todo/` (`dto.go`, `handler.go`): the example of bodies, lists and single resources.
- Planned: the OpenAPI 3.1 null form `type: [T, "null"]` once swag can write it.
- Open topic (see CLAUDE.md): ETag and `If-Match` for lost updates.
