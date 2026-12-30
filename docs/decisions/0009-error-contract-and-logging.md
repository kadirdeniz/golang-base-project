# 0009. Error contract and logging

Status: accepted, 2026-12-27.

## Decision

- Every error answer is `application/problem+json` with `type`, `title` (English), `status`, `requestId` (the `X-Request-ID` response header) and, for validation, `errors`.
- Types:
  - `/problems/validation-error`, 422, with `errors: [{pointer: "#/<field>", code}]`, where code is `required`, `invalid`, `too_long` or `unknown`;
  - `/problems/malformed-body`, 400, for a body that is not valid JSON;
  - `/problems/request-timeout`, 503, when the request deadline passes (0011);
  - `/problems/internal-error`, 500, for unknown errors and panics, without details;
  - `about:blank` with the HTTP status text for every other Fiber error (404, 405, 413, 415, ...);
  - a domain error a client may see gets its own `/problems/<kebab-case>` type in the mapper's `known` table.
- Handlers return errors unchanged; the problem mapper (`internal/adapters/http/problem`) writes every answer.
- Clients localise from `type` and each error's `code`; titles are for developers.
- Errors are logged once:
  - the mapper logs one `Error` line, `Request failed` with `requestId`, `method`, `path`, `error`, for every 5xx it writes;
  - the request log writes one `Info` line, `Request handled`, per request, without the error text;
  - the recover middleware logs a panic with its stack;
  - services and repositories never log.

## Why

One shape for every error keeps clients simple, and logging in one place keeps every failure visible exactly once (research: `docs/research/2026-12-27-go-backend-patterns/README.md`, `docs/research/2026-12-27-api-design/README.md`).

## Where it lives

- `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/{requestlog,recover}.go`, `internal/adapters/http/validation/validation.go`.
