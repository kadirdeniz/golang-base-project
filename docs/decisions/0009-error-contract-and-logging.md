# 0009. Error contract and logging

Status: accepted, 2026-12-27; parameter errors, `invalid-cursor` and `not-found` added, 2026-12-31.

## Decision

- Every error answer is `application/problem+json` with `type`, `title` (English), `status`, `requestId` (the `X-Request-ID` response header) and, for validation and parameter errors, `errors`.
- Types:
  - `/problems/validation-error`, 422, with `errors: [{pointer: "#/<field>", code}]`, where code is `required`, `invalid`, `too_long` or `unknown`; the pointer `#` is the whole body (a PATCH body that is not an object, 0019);
  - `/problems/malformed-body`, 400, for a body that is not valid JSON;
  - `/problems/invalid-parameters`, 400, title `The request parameters are not valid.`, with `errors: [{parameter: "<name>", code}]`, where code is `invalid` or `unknown`, for query and path parameters (0019);
  - `/problems/invalid-cursor`, 400, title `The cursor is not valid for this request.`, without `errors`, for a cursor issued for another sort or filter (0019);
  - `/problems/not-found`, 404, title `The resource was not found.`, for a resource that does not exist: repositories return `ports.ErrNotFound`, and the mapper's `known` table maps it;
  - `/problems/request-timeout`, 503, when the request deadline passes (0011);
  - `/problems/internal-error`, 500, for unknown errors and panics, without details;
  - `about:blank` with the HTTP status text for every other Fiber error (404 for an unknown route, 405, 413, 415, ...);
  - a domain error a client may see gets its own `/problems/<kebab-case>` type in the mapper's `known` table.
- An item of `errors` has `pointer` for a body error or `parameter` for a parameter error, never both; the other member is omitted. An empty query key (`?=1`) gives the one item with neither.
- Handlers return errors unchanged; the problem mapper (`internal/adapters/http/problem`) writes every answer.
- Clients localise from `type` and each error's `code`; titles are for developers.
- Errors are logged once:
  - the mapper logs one `Error` line, `Request failed` with `requestId`, `method`, `path`, `error`, for every 5xx it writes;
  - the request log writes one `Info` line, `Request handled`, per request, without the error text;
  - the recover middleware logs a panic with its stack;
  - services and repositories never log.

## Why

One shape for every error keeps clients simple, and logging in one place keeps every failure visible exactly once (research: `docs/research/2026-12-27-go-backend-patterns/README.md`, `docs/research/2026-12-27-api-design/README.md`).

A parameter is not a place in the body, so a parameter error names it with `parameter` instead of a JSON pointer. A missing resource gets its own type, so clients can tell it from a missing route; a sentinel in the ports keeps HTTP out of the core.

## Where it lives

- `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/{requestlog,recover}.go`, `internal/adapters/http/validation/validation.go`, `internal/adapters/http/params/params.go`, `internal/core/ports/todo.go` (`ErrNotFound`).
