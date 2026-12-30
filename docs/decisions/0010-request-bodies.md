# 0010. Request bodies and responses

Status: accepted, 2026-12-27.

## Decision

- Under `/api/v1`, a request that carries a body must be `application/json`; anything else answers 415 (`RequireJSON` middleware on the group).
- Handlers bind with `c.Bind().WithoutAutoHandling().Body(&req)` and never read `c.Body()`, so the problem mapper sees every bind error.
- JSON uses `encoding/json/v2` for decoding (`RejectUnknownMembers`) and encoding:
  - an unknown member answers 422 with code `unknown` at its pointer;
  - a wrong type answers 422 with code `invalid` at its pointer;
  - only a syntax error answers 400 malformed-body.
- The body limit is 1 MiB, with `StreamRequestBody` so an oversized body answers a 413 problem with `requestId`. A route that needs more raises its own limit.
- DTO validation tags carry the transport rules: `required`, `notblank`, `nocontrol` (no control characters; PostgreSQL text cannot store U+0000), `max=N` (counts characters, not bytes).
- Responses use camelCase JSON. A create answers 201 with the full resource and a `Location` header built from the matched route (`c.Route().Path + "/" + id`).
- A resource the caller may not see answers 404, never 403 (with ownership, after auth).

## Why

Form, multipart and XML bodies bypassed the unknown-member rejection, a NUL character became a 500, and a type mismatch was reported as malformed JSON; the final review of the first slice found all three.

## Where it lives

- `internal/adapters/http/server.go`, `internal/adapters/http/middleware/requirejson.go`, `internal/adapters/http/todo/`.
- Open: a PATCH with `application/merge-patch+json` needs `RequireJSON` widened.
