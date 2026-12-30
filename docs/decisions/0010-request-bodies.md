# 0010. Request bodies and responses

Status: accepted, 2026-12-27; JSON merge patch on PATCH, with `Accept-Patch`, 2026-12-31.

## Decision

- Under `/api/v1`, a request that carries a body must be `application/json`; a PATCH may also be `application/merge-patch+json`, with the same semantics (0019). Media types are compared in any case and without their parameters (`; charset=utf-8`). Anything else answers 415 (`RequireJSON` middleware on the group); a 415 on PATCH carries `Accept-Patch: application/merge-patch+json, application/json`.
- Handlers bind with `c.Bind().WithoutAutoHandling().Body(&req)`; a PATCH handler binds with `c.Bind().WithoutAutoHandling().JSON(&req)`, which uses the app's json/v2 decoder whatever the media type, once `RequireJSON` has checked it. Handlers never read `c.Body()`, so the problem mapper sees every bind error.
- JSON uses `encoding/json/v2` for decoding (`RejectUnknownMembers`) and encoding:
  - an unknown member answers 422 with code `unknown` at its pointer;
  - a wrong type answers 422 with code `invalid` at its pointer;
  - only a syntax error answers 400 malformed-body.
- The body limit is 1 MiB, with `StreamRequestBody` so an oversized body answers a 413 problem with `requestId`. A route that needs more raises its own limit.
- DTO validation tags carry the transport rules: `required`, `notblank`, `nocontrol` (no control characters; PostgreSQL text cannot store U+0000), `max=N` (counts characters, not bytes).
- Responses use camelCase JSON. A create answers 201 with the full resource and a `Location` header built from the matched route (`c.Route().Path + "/" + id`). A get and an update answer 200 with the full resource, and a delete 204 with no body (0019).
- A resource the caller may not see answers 404, never 403 (with ownership, after auth).

## Why

Form, multipart and XML bodies bypassed the unknown-member rejection, a NUL character became a 500, and a type mismatch was reported as malformed JSON; the final review of the first slice found all three.

JSON merge patch (RFC 7396) is the patch format, and its media type is `application/merge-patch+json`. Generated TypeScript clients send `application/json` by default, so PATCH accepts it alike. `Accept-Patch` tells a client which patch formats the server takes (RFC 5789).

## Where it lives

- `internal/adapters/http/server.go`, `internal/adapters/http/middleware/requirejson.go`, `internal/adapters/http/todo/`, `internal/adapters/http/patch/patch.go`.
