# 0009. Error contract and logging

Status: accepted, 2026-12-27; `not-found` added, 2026-12-31; one validation-error type for body and query, `invalid-parameters` removed, a malformed id a 404, 2027-01-01 (0019).

## Decision

- Every error answer is `application/problem+json` with `type`, `title` (English), `status`, `requestId` (the `X-Request-ID` response header) and, for validation, `errors`.
- Types:
  - `/problems/validation-error`, 422, for a body member or a query parameter that is not valid, with `errors`:
    - a body member is `{pointer: "#/<field>", code}`, where code is `required`, `invalid`, `too_long` or `unknown`; the pointer `#` is the whole body;
    - a query parameter is `{parameter: "<name>", code: "invalid"}`, whether its value fails a rule or cannot be parsed. The validation package marks a field named by a `query` or `uri` tag as a parameter, and the mapper also turns a `*fiber.BindError` from the query into this item;
  - `/problems/malformed-body`, 400, for a body that is not valid JSON;
  - `/problems/not-found`, 404, title `The resource was not found.`, for a resource that does not exist and for an id that is not a UUID: repositories and handlers return `ports.ErrNotFound`, and the mapper's `known` table maps it;
  - `/problems/request-timeout`, 503, when the request deadline passes (0011);
  - `/problems/internal-error`, 500, for unknown errors and panics, without details;
  - `about:blank` with the HTTP status text for every other Fiber error (404 for an unknown route, 405, 413, 415, ...);
  - a domain error a client may see gets its own `/problems/<kebab-case>` type in the mapper's `known` table.
- An item of `errors` has `pointer` or `parameter`, never both; the other member is omitted.
- Handlers return errors unchanged; the problem mapper (`internal/adapters/http/problem`) writes every answer.
- Clients localise from `type` and each error's `code`; titles are for developers.
- Errors are logged once:
  - the mapper logs one `Error` line, `Request failed` with `requestId`, `method`, `path`, `error`, for every 5xx it writes;
  - the request log writes one `Info` line, `Request handled`, per request, without the error text;
  - the recover middleware logs a panic with its stack;
  - services and repositories never log.

## Why

One shape for every error keeps clients simple, and logging in one place keeps every failure visible exactly once (research: `docs/research/2026-12-27-go-backend-patterns/README.md`, `docs/research/2026-12-27-api-design/README.md`).

A parameter is not a place in the body, so its item names it with `parameter` instead of a JSON pointer; one type for body and query keeps one error shape for everything a client sent (owner, 2027-01-01). A missing resource gets its own type, so clients can tell it from a missing route; a sentinel in the ports keeps HTTP out of the core. A malformed id names no resource, so it is a 404 like an id without one.

## Where it lives

- `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/{requestlog,recover}.go`, `internal/adapters/http/validation/validation.go`, `internal/core/ports/todo.go` (`ErrNotFound`).
