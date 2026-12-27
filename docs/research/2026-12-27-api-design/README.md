# HTTP API design rules: research (2026-12-27)

Research input for the `backend-developer` agent's API rules. Nothing here is adopted until the
"Decisions to confirm" list at the end has been answered.

- Stack (fixed): Go 1.27, Fiber v3, pgx v5 raw SQL, goose, swag v2 → OpenAPI 3.1, go-playground/validator.
- Fixed conventions (from the brief, not re-argued here): `/api/v1`, RFC 9457 problems with
  `/problems/<kebab-case>` types, 422 `errors[{pointer, code}]`, 400 malformed JSON, 500 with no
  details, camelCase JSON, app-generated UUID v7 IDs, UTC times, `__Host-` session cookie, Fiber
  cross-origin protection, 201/202/204/200.
- Notation: **MUST**/**SHOULD** are proposed rules for us. Each sourced claim links to the page that was
  read (link targets are at the bottom). "(judgment)" marks my own call. Sources were fetched on 2026-12-27.

## 0. Defaults at a glance

| Topic | Default |
|---|---|
| Paths | plural nouns, kebab-case segments, at most 2 levels of nesting, `/users/me` alias |
| Query params | camelCase; `limit`, `cursor`, `sort`, `q`, plus named filter params |
| Actions | `POST /api/v1/{collection}/{id}/{verb}` (decision D1) |
| Update | `PATCH` + JSON merge patch; no `PUT` by default |
| Delete | 204; missing resource → 404 (decision D2) |
| Lists | `{"items": [...], "nextCursor": "..." \| null}`; keyset pagination; `limit` default 20, max 100; no total count |
| Errors | `type` is the stable machine code; English `title`/`detail`; `requestId` extension |
| Idempotency | optional `Idempotency-Key` on side-effecting POSTs; 24 h retention |
| Concurrency | `ETag` from a `version` column; `If-Match` → 412 on mismatch |
| Nulls | responses always contain every field, `null` when there is no value; arrays never null |
| Caching | `Cache-Control: no-store` on every API response unless an endpoint opts in |
| Async | 202 + `Location: /api/v1/operations/{id}` + `Retry-After` |

---

## 1. Resource and URL naming

**Rules**
- MUST use plural nouns for collections: `/api/v1/users`, `/api/v1/users/{userId}`. Sources: [Z#134], [AIP-122], [MS-Graph].
- MUST use kebab-case for multi-word path segments: `/api/v1/email-verifications`. Sources: [Z#129], [MS-Azure] (prefers kebab, also allows camel).
- MUST write path parameters in camelCase in OpenAPI and Fiber (`{userId}`, `:userId`) (judgment).
- MUST use camelCase query parameters (`pageSize`, `createdAfter`), the same casing as JSON. Source: [MS-Azure] ("DO use camel case for query parameter names").
- MUST NOT use trailing slashes or empty segments. Source: [Z#136]. Fiber's `StrictRouting` option controls whether `/users/` matches `/users` ([Fiber-config]); keep one canonical form.
- SHOULD nest at most 2 levels below `/api/v1` (`/users/{userId}/sessions/{sessionId}`), and only when the child's lifecycle depends on the parent. A child that is also fetched on its own gets a top-level path (`/sessions/{sessionId}`). Sources: [Z#147] (≤ 3 levels), [Z#145] (non-nested URLs allowed).
- MAY expose `/api/v1/users/me` as an alias for the caller. Responses MUST still carry the canonical `id`. Source: [AIP-122] ("users/me" aliases; "all data returned from the API must use the canonical resource name").
- Singleton sub-resources (one per parent) use a singular noun with GET/PATCH only: `/users/me/settings` (judgment).
- Non-CRUD operations:
  - Prefer a standard method when the semantics really fit. Do not twist standard methods to fit. Sources: [AIP-136], [MS-Azure] ("DO NOT use an action operation when the operation behavior could reasonably be defined as one of the standard … operations").
  - Plain attribute edits use PATCH. State transitions with business rules or side effects (cancel, archive, verify, resend) MUST be `POST` actions, not a writable `status` field. Source: [AIP-134] ("Update methods should not trigger other side effects … state fields must not be directly writable in update methods").
  - Action URL (decision D1): `POST /api/v1/orders/{orderId}/cancel`, with a kebab-case verb (`/resend-verification`). Stripe and GitHub use this shape (judgment, from their public API layouts). Google uses `…/{id}:cancel` ([AIP-136]) and so does Azure ([MS-Azure], "Performing an Action"). Fiber can route a literal colon only when it is escaped (`` `/v1/name\:verb` ``) ([Fiber-routing]), which is easy to get wrong.
  - Zalando forbids verbs in URLs and models actions as resources (`PUT /article-locks/{id}`) ([Z#141], [Z#138]). Use that shape when the action creates something worth listing (for example `POST /orders/{id}/refunds`) (judgment).

**Conflicts with our conventions**
- Zalando wants snake_case query params and properties ([Z#130], [Z#118]) and advises against `/api` as a base path ([Z#135]). We keep camelCase and `/api/v1`, which matches Azure and Google's JSON mapping.
- Minor: [AIP-148] says person names MUST use `givenName`/`familyName`, "must not use first_name". The brief's example pointer is `#/firstName`. This is low-stakes; see D14.

## 2. HTTP methods and status codes

| Operation | Request | Success | Notes |
|---|---|---|---|
| Create | `POST /api/v1/notes` | **201**, `Location: /api/v1/notes/{id}`, full resource in body | [RFC9110-201]; [Z#148] ("URL to GET the resource MUST be provided in the Location header"); [MS-Azure] |
| Get | `GET /api/v1/notes/{noteId}` | **200** + resource (+ `ETag`) | 404 if missing *or not visible to caller* (§13) |
| List | `GET /api/v1/notes` | **200** + envelope; empty list is 200 with `items: []` | never 404 for an empty collection (judgment) |
| Partial update | `PATCH /api/v1/notes/{noteId}` | **200** + full updated resource | [AIP-134] (response is the resource); [MS-Azure] |
| Full replace | `PUT` not offered by default | n/a | [AIP-134]: Google APIs use PATCH only, because PUT wipes fields that a newer API version added. Allow PUT only for client-keyed "set" semantics (judgment) |
| Delete | `DELETE /api/v1/notes/{noteId}` | **204**, no body | missing → 404 (D2). [RFC9110-DELETE] allows 202/204/200 |
| Action | `POST /api/v1/notes/{noteId}/archive` | **200** + affected resource; **204** only when there is truly nothing to return (logout) | [MS-Azure]: "DO return a 200-OK from a POST Action. Include a body … to allow properties to be added in the future" |
| Async start | `POST /api/v1/exports` | **202**, `Location: /api/v1/operations/{id}`, `Retry-After`, operation in body | [RFC9110-202]; [MS-Azure] LRO; §12 |
| Async status | `GET /api/v1/operations/{operationId}` | **200** + operation | §12 |

Error status selection (MUST use the most specific code, [Z#220]):

| Status | Use for |
|---|---|
| 400 | malformed JSON (fixed), invalid query/path/header parameter, invalid or foreign `cursor`, missing required `Idempotency-Key` ([Idem-draft] §2.7) |
| 401 | no session, or an expired session |
| 403 | caller can see the resource but may not perform this operation; Fiber cross-origin rejection (its default response is 403, [Fiber-csrf]) |
| 404 | unknown route; resource missing or not visible to caller; malformed UUID in a path (judgment: such an ID can never exist) |
| 409 | unique-constraint conflict, invalid state transition ([RFC9110-409]), idempotent request still in flight ([Idem-draft]) |
| 412 | `If-Match` did not match ([RFC9110-412], [RFC9110-IfMatch]) |
| 413 | body over the limit (Fiber `BodyLimit` already returns 413, [Fiber-config]) |
| 415 | unsupported `Content-Type` on a request with a body ([OWASP-REST]); for PATCH also send `Accept-Patch` ([RFC5789]) |
| 422 | validation failure (fixed); idempotency key reused with a different payload ([Idem-draft]) |
| 428 | only if an endpoint *requires* `If-Match` ([RFC6585] §3) |
| 429 | rate limit, with `Retry-After` ([RFC6585] §4, [Z#153]) |
| 500 | unknown error, no details (fixed) |
| 503 | overload or dependency down (Graph: 429 when the *client* exceeds its limits, 503 when the *service* is overloaded, [MS-Graph]) |

- MUST NOT change state in GET/HEAD/OPTIONS. Fiber's cross-origin protection always lets these methods through ([Fiber-csrf]), and [RFC9110-idem] defines them as safe.
- Validation of request *bodies* → 422. Validation of *query/path/header* params → 400. Azure: "DO validate all query parameter and request header values and fail the operation with 400-Bad Request" ([MS-Azure]). The body shape for parameter errors is D7.
- A retry of a non-idempotent method is safe only with an idempotency mechanism ([RFC9110-idem]: a client "SHOULD NOT automatically retry a request with a non-idempotent method unless it has some means to know that the request semantics are actually idempotent").

## 3. PATCH semantics

**Rules**
- MUST use JSON merge patch ([RFC7396]) for PATCH. Sources: [MS-Azure] ("DO create and update resources using PATCH … with JSON Merge Patch"), [Z#148] (merge patch is the first preference). Google uses an `update_mask` field mask instead ([AIP-134]). That is not needed for camelCase JSON clients (judgment).
- MUST accept `Content-Type: application/merge-patch+json`. SHOULD also accept `application/json` with identical semantics, because generated TS clients send that by default (judgment). Anything else → 415 with `Accept-Patch: application/merge-patch+json` ([RFC5789] §2.2, §3.1).
- Semantics per member ([RFC7396]):
  - absent → leave unchanged
  - `null` → clear: set the column to NULL, or to its documented default
  - value → replace
  - arrays are replaced wholesale ("it is not possible to patch … some of the values in an array")
  - nested objects merge recursively
- `null` on a field that cannot be cleared → 422 `{pointer, code: "required"}`. Azure: "If the field cannot be deleted, then return 400-BadRequest" ([MS-Azure]); we use 422 to stay consistent with our validation errors (judgment).
- `{}` → 200 with the unchanged resource. Source: [AIP-134] (empty mask → "treat the request as a no-op and return the existing resource unmodified").
- The PATCH DTO contains only client-writable fields. Read-only fields (`id`, `createdAt`) are unknown members and are rejected (§13). Azure: "Any Read field passed (client can't set Read fields) → 400" ([MS-Azure]).
- SHOULD keep PATCH DTOs flat (scalar members only). Azure: "DO make fields simple and maintain a shallow hierarchy" ([MS-Azure]). A nested object in a PATCH body MUST follow merge semantics or be documented as replaced wholesale. Replacing wholesale deviates from RFC 7396 (judgment).
- PATCH is not idempotent by definition ([RFC5789] §2). Merge patch with absolute values is effectively idempotent. Use `If-Match` (§8) against lost updates.

**Go DTO pattern** (judgment; behaviour checked against the docs and source cited, but pin it with table tests for the cases absent / null / `""` / valid / too long)

```go
package patch

var ErrNull = errors.New("null not allowed")

// Field: may be omitted or set; JSON null is rejected (→ 422 "required").
type Field[T any] struct {
	Set   bool
	Value T
}

func (f *Field[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return ErrNull // json/v2 wraps non-Semantic errors in *json.SemanticError with JSONPointer
	}
	f.Set = true
	return json.Unmarshal(b, &f.Value)
}

// Nullable: may be omitted, set, or cleared with null.
type Nullable[T any] struct {
	Set, Null bool
	Value     T
}

func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	n.Set = true
	if string(b) == "null" {
		n.Null = true
		return nil
	}
	return json.Unmarshal(b, &n.Value)
}
```

```go
type UpdateNoteRequest struct {
	Title patch.Field[string]    `json:"title" validate:"omitnil,min=1,max=200" swaggertype:"string"`
	Body  patch.Nullable[string] `json:"body"  validate:"omitnil,max=10000"      swaggertype:"string"`
}

// Validator: validate only members that were sent with a non-null value.
func patchValue[T any](v reflect.Value) any {
	switch f := v.Interface().(type) {
	case patch.Field[T]:
		if !f.Set { return (*T)(nil) }
		return f.Value
	case patch.Nullable[T]:
		if !f.Set || f.Null { return (*T)(nil) }
		return f.Value
	}
	return nil
}
// Register once per concrete instantiation, before any validation (the method is not thread-safe):
v.RegisterCustomTypeFunc(patchValue[string], patch.Field[string]{}, patch.Nullable[string]{})
```

- Use `encoding/json/v2` (GA in Go 1.27). The v1 docs say "New usages of JSON in Go are encouraged to use encoding/json/v2" ([Go-json]). Errors returned from `UnmarshalJSON` "are wrapped within a SemanticError" ([Go-jsonv2]), and `SemanticError.JSONPointer` gives the RFC 6901 pointer. That maps straight to `errors[].pointer` as `"#" + ptr`.
- Return a **typed** nil `(*T)(nil)` from the custom type func. With an untyped `nil`, validator's `omitnil` does not skip: the source checks `typeOmitNil && (kind != reflect.Invalid && current.IsNil())` ([Validator-src]). `CustomTypeFunc` returns the value that gets validated; it must be registered before validation and is not thread-safe ([Validator]).
- In v1, `UnmarshalJSON` is called "including when the input is a JSON null" ([Go-json]). Cover the same case for v2 in a test.
- swag cannot infer the wrapper types; override them with `swaggertype:"string"` ([Swag-v2]). In the schema, mark `Nullable` members `nullable` and `Field` members non-nullable.
- SQL: one statement with per-field "set" flags, using pgx named args (judgment):
  `SET title = CASE WHEN @title_set THEN @title ELSE title END, body = CASE WHEN @body_set THEN @body ELSE body END, version = version + 1, updated_at = now()`.
- Create DTOs use plain types with `required`. Validator's `required` fails on zero values (`0`, `false`, `""`) ([Validator]), so a required bool or number where zero is valid MUST be a pointer (`*bool` + `required`).

**Conflict**: Zalando requires the same semantics for null and absent ([Z#123]), but also prefers merge patch ([Z#148]), which gives them different meanings. Treat PATCH as the documented exception.

## 4. Pagination

**Default: keyset (cursor) pagination on every list endpoint, from the first release.**
- Why every list from the start: adding pagination later is a breaking change. Sources: [AIP-158] ("RPCs returning collections of data must provide pagination at the outset"), [MS-Azure], [MS-Graph] ("Introducing server-side pagination to existing collections" is breaking).
- Why cursor over offset: offset gives duplicates or misses when rows change between pages, and is slow on big tables. Offset only wins when clients must jump to page N. Source: [Z#160].
- Request: `limit` (default **20**, max **100**) and `cursor` (opaque). Stripe uses a default of 10 and a range of 1–100 ([Stripe-pagination]). GitHub mostly returns 30 by default ([GH-trouble]). `limit` and `cursor` are Zalando's standard names ([Z#137]).
  - `limit` > 100 → clamp to 100. `limit` missing → 20. `limit` < 1 or non-integer → 400. Source: [AIP-158] (coerce down; negative is INVALID_ARGUMENT).
  - The server MAY return fewer items than `limit` ([AIP-158]).
  - If `sort` or a filter differs from the values the cursor was issued for → 400 `/problems/invalid-cursor`. Source: [AIP-158] ("if any arguments are different, the API should send an INVALID_ARGUMENT error").
- Response: `{"items": [...], "nextCursor": "…"}`. `nextCursor` is `null` on the last page (fits our null policy, §10).
  - Fetch `limit + 1` rows to know whether a next page exists (judgment).
  - [AIP-158]: an empty token is the only end-of-collection signal. [MS-Azure] says omit `nextLink` (never null). See D9.
- Cursor encoding:
  - Opaque and URL-safe. Clients MUST NOT parse it. [AIP-158] warns: "Base-64 encoding an otherwise-transparent page token is not a sufficient obfuscation mechanism". [Z#160]: "It usually encodes (encrypts) the page position … and the applied query filters (or a hash over these)".
  - Recommendation (judgment): base64url of AES-256-GCM sealing `{"v":1,"sort":"-createdAt","after":[<sortValue>,"<id>"],"q":"<sha256 of normalized filters>"}`, with the key from config. A tampered or undecryptable cursor → 400.
  - A cursor MUST NOT carry authorization. Each request re-checks access ([AIP-158]).
- No total count by default. It is expensive and hard to remove once clients depend on it. Sources: [Z#254], [MS-Azure] ("YOU SHOULD NOT return a count"). [AIP-158] allows an optional total that may be an estimate. If a screen needs one, see D10.
- Document that items can be skipped or duplicated across pages unless the sort key is immutable ([MS-Azure]). With `id` or `createdAt` ordering this does not happen (judgment).

**PostgreSQL keyset with UUID v7** (judgment, built on [PG-rowcmp] and [RFC9562])
- UUID v7 values "sort as opaque raw bytes" and are "lexicographically sortable while in the textual representation" ([RFC9562] §6.11). PostgreSQL's `uuid` ordering is bytewise, so `ORDER BY id DESC` means roughly newest first. Ordering is exact only to the millisecond and to the clock of whichever instance generated the ID. That is fine for pagination, which only needs a stable total order. Do not promise exact creation order.
- Default sort `-createdAt`, implemented as `ORDER BY id DESC`. `id` is unique, so no tiebreaker is needed:

```sql
-- first page                                    -- $2 = limit + 1
SELECT … FROM notes WHERE owner_id = $1 ORDER BY id DESC LIMIT $2;
-- next pages
SELECT … FROM notes WHERE owner_id = $1 AND id < $3 ORDER BY id DESC LIMIT $2;
-- other sort keys: row comparison + id tiebreak, same direction on both columns
SELECT … FROM notes WHERE owner_id = $1 AND (title, id) > ($3, $4) ORDER BY title, id LIMIT $2;
-- indexes
CREATE INDEX notes_owner_id_id_idx    ON notes (owner_id, id);
CREATE INDEX notes_owner_title_id_idx ON notes (owner_id, title, id);
```

- Prefer two prepared statements over `($3 IS NULL OR id < $3)`. The OR can hide the index range from the planner (judgment).
- Row comparison stops at the first null pair and returns null ([PG-rowcmp]). Sortable columns MUST therefore be `NOT NULL` and indexed together with `id`. Mixed directions (`title ASC, id DESC`) cannot use row comparison, so use the same direction for the tiebreak (judgment).
- If there is a `created_at` column, it MUST agree with the UUID timestamp, or keep sorting by `id` (judgment). PostgreSQL 18+ offers `uuid_extract_timestamp()` and `uuidv7()` ([PG-uuid]); we still generate IDs in the app (fixed).

## 5. Filtering, sorting, field selection

- Filtering: SHOULD use named query params, one per supported field: `?status=active,archived&createdAfter=2026-12-01T00:00:00Z`. Source: [Z#236] (simple query languages via query params).
  - Multiple values are comma-separated. Azure: "a comma-separated list of values (preferred)" ([MS-Azure]).
  - Ranges use `<field>After`/`<field>Before` for times and `<field>Min`/`<field>Max` for numbers (judgment).
  - Full-text search uses `q` ([Z#137]).
  - Do not build a generic filter expression language like [AIP-160]'s `filter` or Azure's OData-style `filter` ([MS-Azure]) until a real need shows up (judgment).
- Unknown query params → 400. Azure: "DO return an error if the client specifies any parameter not supported by the service" ([MS-Azure]). This catches typos such as `?stauts=` that would otherwise silently return everything (judgment).
- Filters are AND-combined and documented per endpoint. Implicit filtering, such as only returning the caller's own records, MUST be documented ([Z#226]).
- Sorting: `sort=createdAt` (ascending) or `sort=-createdAt` (descending); a comma list is possible.
  - This follows [Z#137] (`+`/`-` prefix). [AIP-132] uses `order_by=foo desc` instead.
  - Only fields on a documented allowlist that are backed by an index; anything else → 400. [MS-Azure]: "DO respond with an error … if the client requests sorting by a field that is not supported".
  - Default to one sort field plus the implicit `id` tiebreak (§4).
- Field selection (`fields=`): do not implement by default. It breaks static typing in generated TS clients (judgment). [Z#157] says SHOULD support it. [AIP-157] prefers a small `view` enum (`basic`/`full`, list default `basic`). If payload size becomes a problem, add `view` first.
- Embedding related resources (`expand`/`embed`): not by default ([Z#137]: "Implementing embed correctly is difficult"). Stripe offers `expand` ([Stripe-expand]). Decide per endpoint.

## 6. List response envelope

- MUST return a JSON object, never a bare array: `{"items": [...], "nextCursor": …}`.
  - [Z#110]: "you must always return a JSON object (and not e.g. an array) as a top level data structure to support future extensibility."
  - [MS-Azure]: "DO structure the response to a list operation as an object with a top-level array field."
- Array name: `items` for every list ([Z#248]), not Azure's `value`, Stripe's `data` ([Stripe-pagination]), or a per-resource name ([AIP-158]). A single name lets one generic `Page<T>` type serve all TS clients (judgment).
- Single resources are returned bare, with no `data` wrapper (judgment; Google, Azure and Stripe all do this).
- No pagination in a `Link` header. Zalando forbids Link headers with JSON ([Z#166]); GitHub uses them ([GH-pagination], [RFC8288]). Body fields are easier for fetch clients (judgment).

## 7. Errors beyond the current conventions

**Rules**
- `type` is the stable machine-readable code. RFC 9457: "Consumers MUST use the 'type' URI … as the problem type's primary identifier" ([RFC9457] §3.1.1). Do not add a parallel `code` member.
  - Changing the `type` or status returned for an existing condition is breaking. Sources: [MS-Azure] (error codes "are part of your API contract … and cannot change"), [MS-Graph] ("Changing top-level error codes").
- Each problem type MUST be documented with its type URI, title and status ([RFC9457] §4), plus its extension members. Keep a registry, for example `internal/problems/registry.go` plus a generated docs page (judgment).
  - The type URI SHOULD resolve to HTML docs ([RFC9457] §4). Serve `/problems/<slug>` from the API or the docs site (judgment).
- `title`: short, English, fixed per type; may change only for localization ([RFC9457] §3.1.3).
- `detail`: optional, English, about this occurrence and meant to help the developer fix the request. Clients "SHOULD NOT parse" it ([RFC9457] §3.1.4). Never put internals in it: no SQL, stack traces or upstream errors. Sources: [RFC9457] §5, [Z#177].
- `instance`: leave unset (judgment). Correlation goes through a `requestId` extension member on every problem, 500s included, matched by a response header with the same value. Azure requires an opaque request ID in a response header for support requests ([MS-Azure]). [RFC9457] §3.1.5 would also let `instance` carry `urn:uuid:<requestId>`; see D11.
- Validation `errors[]` items: keep `{pointer, code}`.
  - Add optional machine-readable parameters so clients can localize messages without parsing, for example `{"pointer":"#/title","code":"too_long","max":200}`. AIP-193: "Any request-specific information which contributes to the … message … must be represented within metadata" ([AIP-193]). See D6.
  - [RFC9457] §3's own validation example uses `{detail, pointer}` per item, so our shape is compatible.
- Multiple different problems in one response: return the most relevant one ([RFC9457] §3, "it is RECOMMENDED that the most relevant or urgent problem be represented").
- Unknown extension members MUST be ignored by clients ([RFC9457] §3.2). Adding extension members is therefore non-breaking.
- Localization: the server stays English-only. The web and mobile apps localize from `type` plus `errors[].code` plus params. This follows [AIP-193]: the message "should be in English", and localized text goes in a separate structure. No `Accept-Language` handling in the API for now (judgment).
- Generic HTTP errors (401, 404, 405, 413, 415, 429) still get a typed problem (`/problems/not-found`…) rather than `about:blank`, because clients localize by `type` (judgment). [RFC9457] §4 says truly generic problems are "usually better expressed as plain status codes". Either reading is allowed.

**Conflicts**
- [RFC9457] §3.1.1 recommends absolute `type` URIs. Relative ones are allowed and, if used, "include the full path (e.g., '/types/123')". Our `/problems/<slug>` is a full-path relative URI, so it is acceptable, but clients resolve it against the request URL. See D12.
- Azure says not to document specific error status codes in OpenAPI unless the schema differs ([MS-Azure]). We do document them (§14), because clients switch on them (judgment).

## 8. Idempotency (POST) and optimistic concurrency

**Idempotency-Key**
- SHOULD accept an optional `Idempotency-Key` header on every POST that creates something or has an external side effect (email, payment, job). MUST require it where a duplicate would cost money (decision D5).
  - Source: [Idem-draft] (draft-ietf-httpapi-idempotency-key-header-09, Nov 2026, not yet an RFC). [Z#230] and [Stripe-idempotency] use the same pattern.
  - Stripe accepts keys on all POSTs and says not to send them on GET/DELETE, which are idempotent already ([Stripe-idempotency]).
- Format: the draft makes the header a Structured-Field String (`Idempotency-Key: "8e03…"`) and recommends a UUID ([Idem-draft] §2.1–2.2). Stripe uses unquoted keys of up to 255 characters ([Stripe-idempotency]). Accept both quoted and bare forms. Require a UUID and reject anything else with 400 (judgment). The draft's security section asks to "establish a fixed format … and always validate the key".
- Scope the stored key by the authenticated user plus method plus route. The draft recommends a composite lookup key, so guessing a key does not reveal another client's cached response ([Idem-draft] §5).
- Store a fingerprint (SHA-256 of the canonical body) with the key ([Idem-draft] §2.4).
- Behaviour, from [Idem-draft] §2.6–2.7:
  - first request → process it, then store status and body
  - same key + same fingerprint + completed → replay the stored response
  - same key + different fingerprint → **422** `/problems/idempotency-key-reused`
  - same key while the first request is still in flight → **409** `/problems/idempotency-key-in-use`
  - missing where required → **400**
- Do not store results of requests that failed validation before execution began; the client can retry those (Stripe behaviour, [Stripe-idempotency]).
- Retention: 24 hours, documented. Sources: [Stripe-idempotency] (v1 removes keys "after they're at least 24 hours old"), [Z#230] ("e.g. for 24 hours"), [Idem-draft] §2.3 (the resource SHOULD publish the expiry policy).
- Implementation (judgment): an `idempotency_keys` table with a unique constraint on `(user_id, key)`. Claim the key with `INSERT … ON CONFLICT DO NOTHING` inside the same transaction as the business write, so the key and the side effect commit together. [Z#230]: "the resource and the key cache have to be updated with hard transaction semantics". External side effects, such as sending email, go through an outbox in that transaction.
- Natural idempotency: where a business key exists (email, external order number), a unique constraint → 409 is often enough ([Z#231], secondary key).

**Optimistic concurrency**
- SHOULD return a strong `ETag` on single-resource GET, PATCH and action responses. SHOULD honour `If-Match` on PATCH/PUT/DELETE. A mismatch → **412** problem `/problems/precondition-failed`. Sources: [RFC9110-IfMatch] (strong comparison; MAY answer 412), [RFC9110-412], [MS-Azure] (Conditional Requests table), [AIP-154].
- If the client sends no `If-Match`, apply the change (last write wins). Require `If-Match` (→ **428** when missing, [RFC6585] §3) only on resources where lost updates matter. Source: [AIP-154] ("If the user does not send an etag value at all, the service should permit the request").
- ETag source: an integer `version` column incremented by every UPDATE, sent as `ETag: "<version>"` (judgment).
  - SQL: `UPDATE … SET …, version = version + 1 WHERE id = $1 AND owner_id = $2 AND ($3::bigint IS NULL OR version = $3) RETURNING …`.
  - Zero rows → re-select to tell 404 from 412.
  - Azure prefers a hash of the representation ([MS-Azure]). A version column is cheaper and enforceable in SQL.
  - Zalando's appendix compares four approaches: ETag + If-Match, ETag inside result entities, version numbers, and Last-Modified. It concludes: "use the ETag in result entities or Last-Modified / If-Unmodified-Since" ([Z-optimistic]).
- Lists cannot carry per-item headers. If list screens edit items in place, also expose `version` in the body. Azure: "DO include the id field and etag field (if supported) for each item" ([MS-Azure]). See D8.
- Conditional GET (`If-None-Match` → 304) is optional for user-private data (judgment). GitHub uses it so polling does not count against rate limits ([GH-best]).

## 9. Versioning and breaking changes

- Keep a major version in the path (`/api/v1`, fixed). Never expose minor or patch versions ([AIP-185]). Introduce `/api/v2` only for a breaking change, run v1 and v2 side by side, and give a deprecation period ([AIP-185]).
- Deprecation signals on responses:
  - `Deprecation: @<unix-seconds>`, a Structured-Field Date ([RFC9745]).
  - `Sunset: <HTTP-date>` ([RFC8594]); it MUST NOT be earlier than Deprecation ([RFC9745] §4).
  - `Link: <docs>; rel="deprecation"` ([RFC9745]).
  - Mark the operation `deprecated` in OpenAPI ([Z#187]).
  - GitHub keeps old versions for ≥ 24 months, sends these headers, and returns 410 after sunset ([GH-versions]).
- Mobile clients stay installed for years, so treat every published v1 contract as permanent (judgment).
- Clients MUST tolerate unknown fields and unknown values of open enums ([Z#108], [Stripe-enums]). The web and mobile apps should be built that way from day one.
- **Breaking** (needs v2, or explicit approval). Union of [GH-versions], [AIP-180], [Z#107], [MS-Graph], [MS-Azure]:
  - removing or renaming an endpoint, field, query param or header
  - changing the type or format of a field, or how its value is built (for example the ID format)
  - adding a required request field, param or header; making an optional input required
  - tightening validation on existing input. GitHub: "Adding a new validation rule to an existing parameter". Zalando: "Never change the validation logic to be more restrictive". Lowering a max length counts.
  - removing enum values; adding values to a *closed* response enum
  - changing a default value; changing whether an absent value is serialized as null or omitted ([AIP-180] "Serializing defaults")
  - changing the status code or problem `type` returned for an existing condition
  - adding pagination to an existing unpaginated list; lowering the max page size (judgment)
  - changing authentication or authorization requirements ([GH-versions])
  - changing semantics while keeping the shape. [AIP-180]: "must not change visible behavior or semantics in ways that are likely to break reasonable user code". [Z#107]: never change a field's meaning.
  - significant latency or rate-limit tightening ([MS-Graph])
- **Non-breaking**:
  - adding an endpoint, an optional request field or param, a response field or a response header ([GH-versions])
  - adding values to an *open* response enum ([Stripe-enums], [GH-versions])
  - making a required input optional ([Z#107])
  - adding problem extension members ([RFC9457] §3.2)
- Gray zone: raising a string's max length. [AIP-180] treats it as incompatible because clients size storage by it. Graph lists changing the length of *opaque* strings such as IDs as non-breaking ([MS-Graph]). Default: document generous limits up front (judgment).

**Conflicts**: [Z#115] says "MUST not use URL versioning", and [MS-Azure] says "DO NOT include a version number segment in any operation path" (Azure uses an `api-version` query param with date values). [AIP-185] puts the major version in the path. Our `/api/v1` follows Google and GitHub-style practice.

## 10. Data formats

- **Timestamps**: RFC 3339 `date-time` in UTC with an upper-case `Z`.
  - Sources: [RFC3339]; [Z#169] ("MUST use the upper-case T … and upper-case Z", recommends no offsets); [MS-Azure].
  - Emit exactly millisecond precision, `2026-12-27T10:15:30.123Z` (judgment). JS `Date` holds milliseconds, and Azure caps query-param timestamps at 3 fractional digits ([MS-Azure]).
  - Accept any RFC 3339 offset on input and normalize to UTC.
  - Name fields with an `At` suffix: `createdAt`, `updatedAt`, `deletedAt`. Zalando names date-times with `_at` or `time`/`date` ([Z#235]); Google uses `create_time` ([AIP-142]). camelCase `…At` follows our JSON style.
- **Dates without time**: RFC 3339 `full-date`, `"2026-12-27"`, OpenAPI `format: date`, PostgreSQL `date`. In Go, use a dedicated date type, never `time.Time` at midnight UTC (judgment). Zalando: date "implies the time period from midnight to midnight in the local time zone" ([Z#255]). Name fields `birthDate`, `dueDate` ([Z#235]).
- **Durations**: an integer with the unit in the name (`ttlSeconds`). Source: [MS-Azure] ("DO use a fixed time interval … include the time unit in the property name").
- **UUIDs**:
  - Emit lowercase canonical 8-4-4-4-12; accept any case ([RFC9562] ABNF allows mixed case; [MS-Azure] "case-insensitive").
  - OpenAPI `format: uuid`. Clients treat IDs as opaque ([RFC9562] §6.12, [MS-Azure]).
  - A UUID MUST NOT act as a capability. UUID v7 exposes the creation time; use UUID v4 or random tokens for anything security-related, such as invite or reset tokens ([RFC9562] §8).
- **Money**: never a JSON float. Recommendation (D3): `{"amount": 1234, "currency": "EUR"}`, an integer in minor units, stored as PostgreSQL `bigint`, plus ISO 4217 currency. Stripe does this: "1000 to charge 10 USD" and zero-decimal currencies such as JPY ([Stripe-currencies]). The alternative is Zalando's `amount` as a decimal number plus `currency` ([Z#173]), which JS parses into a binary float.
- **Other decimals** (rates, quantities): a JSON string with `format: decimal` and PostgreSQL `numeric` (judgment). Integers stay within ±2^53−1 ([MS-Azure]). Zalando: always state `int32`/`int64`/`decimal` formats ([Z#171]).
- **Enums**:
  - String values in lowercase snake_case (`pending_review`) (D13).
  - Sources disagree: [AIP-126] uses kebab-case for string enums; [Z#240] uses UPPER_SNAKE; [MS-Azure] examples are PascalCase; Stripe uses lower snake_case. snake_case matches our validation codes (`too_short`) (judgment).
  - Every response enum is documented as **open** (may gain values) or **closed**. Default: open. Sources: [Stripe-enums], [MS-Azure] (extensible enums), [Z#112].
  - Request values are validated strictly against the currently documented set ([Stripe-enums]; [MS-Azure] "YOU SHOULD NOT accept a value … not one of the values defined").
  - OpenAPI: closed enums use `enum`; open enums use `examples` plus an "Extensible enum" note in the description ([Z#112]).
  - Never remove values ([MS-Azure]).
- **Null vs omitted** (D4):
  - Responses always include every documented field. "No value" is `null`. Arrays are never null (`[]`), booleans never null. This gives TS clients a stable `T | null` shape (judgment). Stripe and GitHub responses do this (for example Stripe list examples contain `"email": null`, [Stripe-pagination]).
  - Supporting sources: [Z#124] (no null arrays), [Z#122] (no null booleans).
  - `encoding/json/v2` marshals nil slices as `[]` by default (`FormatNilSliceAsNull` defaults to false) ([Go-jsonv2]), and nil pointers as `null`. So: no `omitempty`/`omitzero` on response DTOs.
  - Requests: on create, omitted and `null` mean the same thing ([Z#123]). On PATCH, see §3.
  - Conflict: [MS-Azure] says "DO NOT send JSON fields with a null value … just not send this field at all". Whichever we pick, changing it later is breaking ([AIP-180]).

## 11. Rate limiting and caching headers

**Rate limiting**
- Over the limit → **429** problem `/problems/rate-limited` with `Retry-After: <seconds>`. Sources: [RFC6585] §4, [Z#153] (prefer seconds).
- Limit per IP before auth and per user after auth. Use stricter limits on login, signup, password reset, OTP and email-sending endpoints. Sources: [OWASP-API4] ("Limit/throttle how many times … a single API client/user can execute a single operation (e.g. validate an OTP …)"), Fiber `limiter` middleware (judgment).
- Quota headers (D15):
  - The IETF `RateLimit` / `RateLimit-Policy` fields are still a draft (draft-ietf-httpapi-ratelimit-headers-12, Nov 2026). Example: `RateLimit: default;a=50;w=30` ([RateLimit-draft]).
  - GitHub and Zalando use `X-RateLimit-Limit/Remaining/Reset` ([GH-ratelimit], [Z#153]).
  - Recommendation: only `Retry-After` on 429 now. Add the IETF fields once they are published as an RFC (judgment).
  - The draft warns not to disclose capacity information to untrusted parties ([RateLimit-draft] §9.2).
- A multi-instance deployment needs a shared counter store (Redis or PostgreSQL); in-memory counters work only for a single instance (judgment).

**Caching**
- Default on every `/api` response (judgment, built on the sources):
  - `Cache-Control: no-store` ([OWASP-REST] security headers)
  - `X-Content-Type-Options: nosniff`
  - `Content-Security-Policy: frame-ancestors 'none'` ([OWASP-REST])
- Why this matters for cookie auth: RFC 9111's rule that stops shared caches from reusing authenticated responses covers only requests with an `Authorization` header ([RFC9111] §3.5). Cookie-authenticated responses get no such protection, so they MUST say `no-store` (or `private`, [RFC9111] §5.2.2.7) explicitly (judgment).
- Public, user-independent endpoints may opt in to `Cache-Control: public, max-age=N` plus `ETag`, and MUST document that they are cacheable ([Z#227]).

## 12. Bulk/batch and long-running operations

**Batch**
- Avoid batch endpoints until a client really needs one (judgment).
- When needed: `POST /api/v1/notes/batch-create` (or `/batch-update`, `/batch-delete`), following the action style chosen in D1. Google uses `:batchCreate` ([AIP-233]). The body is `{"items": [...]}`. Document the max item count, default 100 ([AIP-233]: document "the maximum number of requests allowed").
- Synchronous batches MUST be atomic (one transaction): either all items succeed (200/201 with all results) or one problem comes back. A validation failure → 422 with pointers such as `#/items/3/title`. Source: [AIP-233]/[AIP-234] ("Synchronous batch create must be atomic"; plain database pass-throughs should be atomic).
- Partial success only in async batches (202 + operation whose result lists per-item outcomes). Zalando requires 207 Multi-Status whenever a batch can partially fail ([Z#152]). Making synchronous batches atomic avoids the case entirely.
- Bulk delete with a body uses POST, not DELETE. [RFC9110-DELETE]: content in a DELETE "has no generally defined semantics … might lead some implementations to reject the request"; [Z#148] says the same.

**Long-running operations**
- Go async when p99 would exceed about 1 s, or when the work depends on slow external systems. Source: [MS-Azure] ("DO implement an operation as an LRO if the 99th percentile response time is greater than 1 second").
- Validate as much as possible before answering 202 ([MS-Azure]).
- Start: **202** with `Location: /api/v1/operations/{operationId}`, `Retry-After: <s>`, and the operation in the body. [RFC9110-202]: the response "ought to describe the request's current status and point to (or embed) a status monitor". Azure returns 202 even when the work finished early ([MS-Azure]).
- Operation resource (from Azure's status monitor and Google's Operation, [AIP-151]):

```json
{
  "id": "0194…", "kind": "notes_export",
  "status": "pending | running | succeeded | failed | canceled",
  "createdAt": "…", "updatedAt": "…", "completedAt": null,
  "result": null,
  "error": null
}
```

  - `error` is an RFC 9457 problem when `status` is `failed`.
  - `result` holds the result, or the created resource's id and URL, when `status` is `succeeded`.
- `GET /api/v1/operations/{id}` → 200, with `Retry-After` while not terminal. Keep finished operations for at least 24 h ([MS-Azure]). Only the owner can read an operation (§13).
- Optional cancel: `POST /api/v1/operations/{id}/cancel`.
- Worker implementation (judgment): an `operations` table plus workers that claim rows with `FOR UPDATE SKIP LOCKED`.
- Conflict: Zalando's preferred pattern is `POST /report-jobs` → **201** creating a job resource ([Z#253]). Our fixed 202 convention matches Azure and RFC 9110.

## 13. Security rules an API agent must not miss

**Object-level authorization (IDOR/BOLA)**
- Every handler that takes an ID from the client MUST check that the caller may access *that* record. Source: [OWASP-API1] ("in every function that uses an input from the client to access a record").
- Put ownership or tenancy in the SQL predicate (`WHERE id = $1 AND owner_id = $2`), not in a "load, then compare" step that is easy to forget on new code paths (judgment).
- A list is always scoped server-side to the caller. A client-supplied `ownerId`/`userId` filter MUST NOT replace that scoping (judgment).
- A record the caller may not see → **404**, the same response as a missing record. Return 403 only when the caller can see the resource but may not perform the operation. Sources: [MS-Azure] ("DO return a 403-Forbidden … unless this would leak information about the existence of the resource … in which case … 404"), [MS-Graph], [GH-trouble] (GitHub returns 404 "to avoid confirming the existence of private repositories"). Conflict: [AIP-193] says 403 regardless of existence, checked before existence.
- Function-level authorization: role checks on admin route groups as middleware, plus a check in the handler ([OWASP-API5]).
- Write tests asserting that user A gets 404 on every endpoint for user B's IDs ([OWASP-API1]: "Write tests to evaluate the vulnerability of the authorization mechanism").

**Mass assignment and over-exposure**
- One request DTO per operation (`CreateNoteRequest`, `UpdateNoteRequest`), holding only client-writable fields. Never decode into DB or domain structs. Source: [OWASP-Mass] (DTOs and allowlists; "Do not rely on a block-list").
- Response DTOs are mapped field by field. Never marshal DB row structs. Never return secrets (password hashes, tokens) from GET. Sources: [OWASP-API3] ("cherry-pick specific object properties"), [MS-Azure] ("DO NOT return secret fields via GET").
- Reject unknown body members with 422 code `unknown` (D6). Sources: [Z#109] ("Unknown input fields … should not be ignored … provide error feedback … via an HTTP 400"), [MS-Azure] (400). For Fiber, set `JSONDecoder: func(b []byte, v any) error { return json.Unmarshal(b, v, json.RejectUnknownMembers(true)) }` with `encoding/json/v2` ([Fiber-config], [Go-jsonv2]).
- json/v2 also matches names case-sensitively and rejects duplicate names by default. v1 matches case-insensitively and allows duplicates, which the Go docs describe as a security risk ([Go-jsonv2] "Security Considerations"). This is another reason to use v2.

**Input size and resource limits**
- Global `BodyLimit` of 1 MiB (Fiber's default is 4 MiB, and it answers 413). Raise it per route for uploads (judgment; [Fiber-config]).
- Set `ReadTimeout`, which is unlimited by default ([Fiber-config]).
- Every string has `max`, every array a max item count, every number min/max, and `limit` is capped. Source: [OWASP-API4] ("Define and enforce a maximum size of data on all incoming parameters and payloads").
- Require `Content-Type: application/json` (or merge-patch for PATCH) on requests with bodies; otherwise 415 ([OWASP-REST]).
  - Fiber's `Bind()` chooses the decoder from Content-Type: form, XML, msgpack and CBOR all bind into the same struct, and any `+json` suffix binds as JSON ([Fiber-bind]).
  - With no Content-Type, Fiber does not read the body at all ([Fiber-bind]), so the request would surface as misleading `required` errors.
  - So: check the media type first (415), then bind JSON explicitly. Form-encoded bodies are also CORS "simple requests" (judgment).

**Cookie auth, CSRF and CORS**
- Session cookie: `__Host-` prefix (fixed), `Secure`, `HttpOnly`, `Path=/`, no `Domain`, `SameSite=Lax` (judgment).
- Fiber `csrf.NewCrossOriginProtection` rejects unsafe cross-origin browser requests based on `Sec-Fetch-Site` and `Origin`, following Go's `net/http.CrossOriginProtection` ([Fiber-csrf]; OWASP accepts Fetch Metadata for modern browsers, [OWASP-CSRF]). Three consequences:
  - A sibling subdomain (`app.example.com` → `api.example.com`) counts as cross-origin and is rejected unless listed in `TrustedOrigins` ([Fiber-csrf]).
  - Requests with neither header (native mobile, curl) are allowed, so this is not authentication ([Fiber-csrf]).
  - Behind a proxy that rewrites `Host`, add the public origin to `TrustedOrigins` ([Fiber-csrf]).
- CORS (D16): best is to serve the API same-origin through the Next.js origin (rewrite/proxy) so no CORS is needed (judgment). Otherwise configure explicit `AllowOrigins` plus `AllowCredentials: true`. Fiber refuses wildcard origins with credentials, and `AllowOriginsFunc` must never return true for every origin ([Fiber-cors]).
- Mobile: native clients can use the cookie, but token auth is a separate product decision (D17).

**Other**
- Pagination cursors and idempotency keys grant no access ([AIP-158], [Idem-draft] §5).
- Problems never include internals ([RFC9457] §5).
- Login, signup and reset endpoints MUST NOT reveal whether an account exists, through status, body or timing (judgment).

## 14. OpenAPI: what every operation MUST contain

Generate with swag v2 using the `--v3.1` flag. Without it, swag does not emit OpenAPI 3.1 (default `false`, [Swag-v2]). Every OpenAPI document is published ([Z#192]).

Per operation:
1. `@ID`: a stable camelCase `verbNoun` (`listNotes`, `archiveNote`). Generated TS clients use it as the function name, so renaming it breaks them (judgment).
2. `@Summary` (one imperative line) and `@Description`, which MUST state:
   - who may call it and the ownership rule (for example "only the note's owner; others get 404")
   - side effects
   - idempotency (including `Idempotency-Key` support)
   - whether it is sync or async
   - implicit filtering ([Z#226])
3. `@Tags`: the resource group (`notes`). `@Security`: the session cookie scheme.
4. `@Accept` / `@Produce`: the exact media types (`json`, `application/merge-patch+json`, `application/problem+json`).
5. `@Param` for every path, query and header param. Include type, `format` (uuid, date-time), required, default, min/max, and enum. For `limit`, state the default and the maximum ([AIP-132]: "document the maximum").
6. Request body schema whose constraints mirror the validator tags (`minLength`, `maxLength`, `minimum`, `maximum`, `format`, `enum`), with an example. Constraints are part of the contract: tightening them is breaking (§9). [Z#109]: "Be accurate in defining input data constraints".
7. `@Success`: the exact status and schema, plus `@Header` for `Location`, `ETag`, `Retry-After`, and `Deprecation`/`Sunset` where they apply.
8. Response schemas: every field listed as `required`, `nullable` marked where `null` is possible (§10), server fields `readOnly`, and each enum marked open or closed ([Z#112]).
9. `@Failure` for each status the endpoint can return, with the `Problem` schema. The description lists the problem `type`s that can occur ([Z#151]: "MUST specify success and error responses"). A shared `ValidationProblem` schema covers `errors[]`.
10. `@Deprecated` when deprecated ([Z#187]). Mark cacheable endpoints ([Z#227]).
11. A problem-type catalogue (type, title, status, extensions) published next to the spec ([RFC9457] §4).

---

## Decisions to confirm

Each item gives my recommended default first.

| # | Decision | Recommended default | Alternatives and who disagrees |
|---|---|---|---|
| D1 | Action URL style | `POST /{collection}/{id}/{verb}` (Stripe/GitHub shape; no Fiber colon escaping) | `/{id}:verb` ([AIP-136], [MS-Azure]); noun sub-resources only ([Z#141]) |
| D2 | DELETE on a missing or invisible resource | 404 (client treats 404 on DELETE as "already gone") | Always 204 ([MS-Azure], which treats DELETE as idempotent in its response too); [AIP-135] and [Z#148] use 404 |
| D3 | Money representation | integer minor units + ISO 4217 code ([Stripe-currencies]) | decimal number ([Z#173]); decimal string |
| D4 | Null vs omitted in responses | always present, `null` for no value; arrays `[]` | omit null fields ([MS-Azure]); locked forever once shipped ([AIP-180]) |
| D5 | Where `Idempotency-Key` is required | optional on all side-effecting POSTs; required on payment/money endpoints | required on all POSTs; Azure's `Repeatability-Request-ID`/`Repeatability-First-Sent` headers (OASIS Repeatable Requests, [MS-Azure]) |
| D6 | Validation code set | extend to `required`, `invalid`, `too_short`, `too_long`, **`too_small`, `too_large`** (numbers), **`unknown`** (unknown member); add optional `min`/`max` params on items | keep 4 codes and silently ignore unknown members (Postel); reject unknown members with 400 ([Z#109], [MS-Azure]) |
| D7 | Error shape for invalid query/path params | 400 `/problems/invalid-parameter` with `errors[{parameter, code}]` | 422 with the same body; pointer-like `#/query/limit` |
| D8 | Where the version/ETag lives | `ETag` header on single resources; add a `version` body field only for resources edited from lists | always in the body as well ([MS-Azure] per-item etag; [Z-optimistic] recommends ETag in result entities) |
| D9 | Last-page cursor | `"nextCursor": null` | omit the field ([MS-Azure] "DO NOT return the nextLink field with a value of null"); empty string ([AIP-158]) |
| D10 | Total counts | none; per-screen exception via explicit `includeTotal=true` that may be an estimate | `Prefer: return=total-count` ([Z#254]); always include (rejected by [Z#254], [MS-Azure]) |
| D11 | Request correlation in problems | `requestId` extension + response header | `instance: "urn:uuid:<id>"` ([RFC9457] §3.1.5) |
| D12 | Problem `type` URIs | keep relative `/problems/<slug>` and serve docs at that path | absolute `https://api.<domain>/problems/<slug>` ([RFC9457] recommends absolute) |
| D13 | Enum value casing | `lower_snake_case` | kebab-case ([AIP-126]); `UPPER_SNAKE` ([Z#240]); PascalCase (Azure examples) |
| D14 | Person-name fields | keep `firstName`/`lastName` (product language) | `givenName`/`familyName` ([AIP-148] "must not use first_name") |
| D15 | Rate-limit headers | `Retry-After` on 429 only | IETF draft `RateLimit`/`RateLimit-Policy` ([RateLimit-draft]); `X-RateLimit-*` ([GH-ratelimit], [Z#153]) |
| D16 | Web deployment topology | Next.js proxies `/api/*` to Go (same origin, no CORS) | separate API subdomain: CORS allowlist + `TrustedOrigins` ([Fiber-csrf], [Fiber-cors]) |
| D17 | Mobile auth | reuse the session cookie via the native HTTP client's cookie jar | bearer tokens for mobile only (needs a separate CSRF/auth story) (product decision) |
| D18 | Offset pagination | not offered | allow `offset` on admin tables that need page jumps ([Z#160] trade-offs) |
| D19 | PUT support | not offered; PATCH only ([AIP-134]) | PUT for full replace ([MS-Azure], [Z#148]) |
| D20 | Field selection / expand | neither by default; add `view=basic\|full` first ([AIP-157]) | `fields=` ([Z#157]); `expand=` ([Stripe-expand]) |
| D21 | Soft delete | hard delete (204) unless the domain needs restore; then `deletedAt` + `POST …/restore` ([AIP-164] returns the resource) | soft delete everywhere |

---

## Sources

[AIP-122]: https://google.aip.dev/122
[AIP-126]: https://google.aip.dev/126
[AIP-132]: https://google.aip.dev/132
[AIP-134]: https://google.aip.dev/134
[AIP-135]: https://google.aip.dev/135
[AIP-136]: https://google.aip.dev/136
[AIP-142]: https://google.aip.dev/142
[AIP-148]: https://google.aip.dev/148
[AIP-151]: https://google.aip.dev/151
[AIP-154]: https://google.aip.dev/154
[AIP-157]: https://google.aip.dev/157
[AIP-158]: https://google.aip.dev/158
[AIP-160]: https://google.aip.dev/160
[AIP-164]: https://google.aip.dev/164
[AIP-180]: https://google.aip.dev/180
[AIP-185]: https://google.aip.dev/185
[AIP-193]: https://google.aip.dev/193
[AIP-233]: https://google.aip.dev/233
[AIP-234]: https://google.aip.dev/234
[MS-Azure]: https://github.com/microsoft/api-guidelines/blob/vNext/azure/Guidelines.md
[MS-Graph]: https://github.com/microsoft/api-guidelines/blob/vNext/graph/GuidelinesGraph.md
[Z#107]: https://opensource.zalando.com/restful-api-guidelines/#107
[Z#108]: https://opensource.zalando.com/restful-api-guidelines/#108
[Z#109]: https://opensource.zalando.com/restful-api-guidelines/#109
[Z#110]: https://opensource.zalando.com/restful-api-guidelines/#110
[Z#112]: https://opensource.zalando.com/restful-api-guidelines/#112
[Z#115]: https://opensource.zalando.com/restful-api-guidelines/#115
[Z#118]: https://opensource.zalando.com/restful-api-guidelines/#118
[Z#122]: https://opensource.zalando.com/restful-api-guidelines/#122
[Z#123]: https://opensource.zalando.com/restful-api-guidelines/#123
[Z#124]: https://opensource.zalando.com/restful-api-guidelines/#124
[Z#129]: https://opensource.zalando.com/restful-api-guidelines/#129
[Z#130]: https://opensource.zalando.com/restful-api-guidelines/#130
[Z#134]: https://opensource.zalando.com/restful-api-guidelines/#134
[Z#135]: https://opensource.zalando.com/restful-api-guidelines/#135
[Z#136]: https://opensource.zalando.com/restful-api-guidelines/#136
[Z#137]: https://opensource.zalando.com/restful-api-guidelines/#137
[Z#138]: https://opensource.zalando.com/restful-api-guidelines/#138
[Z#141]: https://opensource.zalando.com/restful-api-guidelines/#141
[Z#145]: https://opensource.zalando.com/restful-api-guidelines/#145
[Z#147]: https://opensource.zalando.com/restful-api-guidelines/#147
[Z#148]: https://opensource.zalando.com/restful-api-guidelines/#148
[Z#151]: https://opensource.zalando.com/restful-api-guidelines/#151
[Z#152]: https://opensource.zalando.com/restful-api-guidelines/#152
[Z#153]: https://opensource.zalando.com/restful-api-guidelines/#153
[Z#157]: https://opensource.zalando.com/restful-api-guidelines/#157
[Z#160]: https://opensource.zalando.com/restful-api-guidelines/#160
[Z#166]: https://opensource.zalando.com/restful-api-guidelines/#166
[Z#169]: https://opensource.zalando.com/restful-api-guidelines/#169
[Z#171]: https://opensource.zalando.com/restful-api-guidelines/#171
[Z#173]: https://opensource.zalando.com/restful-api-guidelines/#173
[Z#177]: https://opensource.zalando.com/restful-api-guidelines/#177
[Z#187]: https://opensource.zalando.com/restful-api-guidelines/#187
[Z#192]: https://opensource.zalando.com/restful-api-guidelines/#192
[Z#220]: https://opensource.zalando.com/restful-api-guidelines/#220
[Z#226]: https://opensource.zalando.com/restful-api-guidelines/#226
[Z#227]: https://opensource.zalando.com/restful-api-guidelines/#227
[Z#230]: https://opensource.zalando.com/restful-api-guidelines/#230
[Z#231]: https://opensource.zalando.com/restful-api-guidelines/#231
[Z#235]: https://opensource.zalando.com/restful-api-guidelines/#235
[Z#236]: https://opensource.zalando.com/restful-api-guidelines/#236
[Z#240]: https://opensource.zalando.com/restful-api-guidelines/#240
[Z#248]: https://opensource.zalando.com/restful-api-guidelines/#248
[Z#253]: https://opensource.zalando.com/restful-api-guidelines/#253
[Z#254]: https://opensource.zalando.com/restful-api-guidelines/#254
[Z#255]: https://opensource.zalando.com/restful-api-guidelines/#255
[Z-optimistic]: https://opensource.zalando.com/restful-api-guidelines/#optimistic-locking
[RFC9110-idem]: https://www.rfc-editor.org/rfc/rfc9110#section-9.2.2
[RFC9110-DELETE]: https://www.rfc-editor.org/rfc/rfc9110#section-9.3.5
[RFC9110-IfMatch]: https://www.rfc-editor.org/rfc/rfc9110#section-13.1.1
[RFC9110-201]: https://www.rfc-editor.org/rfc/rfc9110#section-15.3.2
[RFC9110-202]: https://www.rfc-editor.org/rfc/rfc9110#section-15.3.3
[RFC9110-409]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.10
[RFC9110-412]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.13
[RFC9111]: https://www.rfc-editor.org/rfc/rfc9111
[RFC9457]: https://www.rfc-editor.org/rfc/rfc9457
[RFC8288]: https://www.rfc-editor.org/rfc/rfc8288
[RFC5789]: https://www.rfc-editor.org/rfc/rfc5789
[RFC7396]: https://www.rfc-editor.org/rfc/rfc7396
[RFC6585]: https://www.rfc-editor.org/rfc/rfc6585
[RFC9745]: https://www.rfc-editor.org/rfc/rfc9745
[RFC8594]: https://www.rfc-editor.org/rfc/rfc8594
[RFC3339]: https://www.rfc-editor.org/rfc/rfc3339
[RFC9562]: https://www.rfc-editor.org/rfc/rfc9562
[Idem-draft]: https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/
[RateLimit-draft]: https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/
[Stripe-idempotency]: https://docs.stripe.com/api/idempotent_requests
[Stripe-pagination]: https://docs.stripe.com/api/pagination
[Stripe-expand]: https://docs.stripe.com/api/expanding_objects
[Stripe-enums]: https://docs.stripe.com/api/enums
[Stripe-currencies]: https://docs.stripe.com/currencies
[GH-versions]: https://docs.github.com/en/rest/about-the-rest-api/api-versions
[GH-pagination]: https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api
[GH-ratelimit]: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api
[GH-best]: https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api
[GH-trouble]: https://docs.github.com/en/rest/using-the-rest-api/troubleshooting-the-rest-api
[OWASP-API1]: https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/
[OWASP-API3]: https://owasp.org/API-Security/editions/2023/en/0xa3-broken-object-property-level-authorization/
[OWASP-API4]: https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/
[OWASP-API5]: https://owasp.org/API-Security/editions/2023/en/0xa5-broken-function-level-authorization/
[OWASP-Mass]: https://cheatsheetseries.owasp.org/cheatsheets/Mass_Assignment_Cheat_Sheet.html
[OWASP-CSRF]: https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html
[OWASP-REST]: https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html
[PG-rowcmp]: https://www.postgresql.org/docs/current/functions-comparisons.html
[PG-uuid]: https://www.postgresql.org/docs/current/functions-uuid.html
[Go-json]: https://pkg.go.dev/encoding/json
[Go-jsonv2]: https://pkg.go.dev/encoding/json/v2
[Validator]: https://pkg.go.dev/github.com/go-playground/validator/v10
[Validator-src]: https://github.com/go-playground/validator/blob/master/validator.go
[Fiber-config]: https://docs.gofiber.io/api/fiber
[Fiber-routing]: https://docs.gofiber.io/guide/routing
[Fiber-bind]: https://docs.gofiber.io/api/bind
[Fiber-csrf]: https://docs.gofiber.io/middleware/csrf
[Fiber-cors]: https://docs.gofiber.io/middleware/cors
[Swag-v2]: https://github.com/swaggo/swag/blob/v2/README.md
