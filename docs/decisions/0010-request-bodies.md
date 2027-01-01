# 0010. Request bodies and responses

Status: accepted, 2026-12-27; PATCH bodies and the get, update and delete answers, 2026-12-31; PATCH takes `application/json` only, without merge patch and `Accept-Patch`, 2027-01-01.

## Decision

- Under `/api/v1`, a request that carries a body must be `application/json`, PATCH included; anything else answers 415 (`RequireJSON` middleware on the group).
- Handlers bind with `c.Bind().WithoutAutoHandling().Body(&req)` and never read `c.Body()`, so the problem mapper sees every bind error.
- JSON uses `encoding/json/v2` for decoding (`RejectUnknownMembers`) and encoding:
  - an unknown member answers 422 with code `unknown` at its pointer;
  - a wrong type answers 422 with code `invalid` at its pointer;
  - only a syntax error answers 400 malformed-body.
- The body limit is 1 MiB, with `StreamRequestBody` so an oversized body answers a 413 problem with `requestId`. A route that needs more raises its own limit.
- DTO validation tags carry the transport rules: `required`, `notblank`, `nocontrol` (no control characters; PostgreSQL text cannot store U+0000), `max=N` (counts characters, not bytes).
- A PATCH body holds the members to change, each a pointer in the DTO: an absent or `null` member leaves its field unchanged, and a member with a value follows its create rules. `{}` and a `null` body change only `updatedAt`; an array or a string is a 422 at `#`.
- Responses use camelCase JSON. A create answers 201 with the full resource and a `Location` header built from the matched route (`c.Route().Path + "/" + id`). A get and an update answer 200 with the full resource, and a delete 204 with no body (0019).
- A resource the caller may not see answers 404, never 403 (with ownership, after auth).

## Why

Form, multipart and XML bodies bypassed the unknown-member rejection, a NUL character became a 500, and a type mismatch was reported as malformed JSON; the final review of the first slice found all three.

PATCH takes the one media type every other body takes, the one generated TypeScript clients send, so it needs no rule of its own (owner, 2027-01-01). A `null` member is treated as absent because neither writable todo member can be cleared, so ignoring it loses nothing and the DTO stays plain pointers; a member that can be cleared will need a type that tells `null` from absent, decided when a resource gets one.

## Where it lives

- `internal/adapters/http/server.go`, `internal/adapters/http/middleware/requirejson.go`, `internal/adapters/http/todo/`.
