# Go backend patterns: research for the reference project

Date: 2026-12-27. Audience: the `backend-developer` agent and the people who maintain it.

How to read this:
- Each topic gives the **rule** (what to do), the **why** (with source URLs inline), and any **conflict** with our conventions.
- "(judgment)" marks my own call. Anything else cites a page that was read for this research.
- The layout, the tools and the conventions listed in the brief are fixed. This document works inside them.
- Code snippets follow our convention: no comments.

Versions checked on 2026-12-27:
- Fiber v3.8.0 is the latest release, and v3 requires Go 1.26 or later ([releases](https://github.com/gofiber/fiber/releases), [whats_new](https://docs.gofiber.io/whats_new)).
- pgx v5.14.1 (Dec 26, 2026) is the latest, and it supports PostgreSQL 15 and later ([CHANGELOG](https://github.com/jackc/pgx/blob/master/CHANGELOG.md), [README](https://github.com/jackc/pgx/blob/master/README.md)).
- The current PostgreSQL major is 19 (released Nov 19, 2026). PostgreSQL 18 is supported until Nov 2030 ([versioning](https://www.postgresql.org/support/versioning/)).
- zap is at v1.28.0 ([pkg.go.dev](https://pkg.go.dev/go.uber.org/zap)).
- `errors.AsType[E]` was added in Go 1.26 ([pkg.go.dev/errors](https://pkg.go.dev/errors)), so every snippet below can use it.

---

## 0. Reference codebases compared

| Repo | Adoption | What it does differently | Adopt? |
|---|---|---|---|
| [ThreeDotsLabs/wild-workouts-go-ddd-example](https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example) | 6.5k★ | Uses CQRS with one handler type per command, each in its own file ([basic-cqrs](https://threedots.tech/post/basic-cqrs-in-go/)). Domain types have private fields and constructors ([ddd-lite](https://threedots.tech/post/ddd-lite-in-go-introduction/)). Repositories use `UpdateX(ctx, id, updateFn)` and own the transaction ([repository-pattern](https://threedots.tech/post/repository-pattern-in-go/)). The user is passed as an explicit parameter, and the authorization check runs inside the update callback ([clean-architecture](https://threedots.tech/post/introducing-clean-architecture/); `internal/trainings/app/command/cancel_training.go`). Interfaces sit next to their consumer, with no shared ports layer. | **Yes**: one file per use case, the actor as an explicit input, read models for queries. **No**: UpdateFn, private-field entities. Both conflict with fixed conventions; see §3.2 and §6. |
| [ardanlabs/service](https://github.com/ardanlabs/service) | 4.1k★ | Authorization runs in route middleware through OPA rules, including `rule_admin_or_subject` (`app/sdk/mid/authorize.go`, `app/sdk/auth/rego/authorization.rego`). Middleware begins the transaction and puts it in the context. The app layer then extracts it and rebuilds the business and store objects with `NewWithTx(tx)` (`app/sdk/mid/transaction.go`, `app/domain/tranapp/tranapp.go`). Errors carry codes and `FieldErrors` (`app/sdk/errs/errs.go`). The store maps 23505 to `ErrDBDuplicatedEntry`, and the business layer maps that to `ErrUniqueEmail` (`business/sdk/sqldb/sqldb.go`). | **Yes**: coarse role rules in middleware, the field-error shape, `errors.AsType`. **No**: transactions begun in middleware (too wide), OPA (too heavy for a reference). |
| [evrone/go-clean-template](https://github.com/evrone/go-clean-template) | 7.7k★, active | Closest to our stack: Fiber v3.8.0, pgx v5, `exaring/otelpgx`, `gofiber/contrib/v3/otel` and `/prometheus`, validator (`go.mod`). Use cases take `userID`, and `Update`/`Delete`/`List` filter on `user_id` in SQL (`internal/repo/persistent/task/task.go`). | **Yes**: ownership scoping in SQL, otelpgx plus the contrib otel middleware. **No**: `GetByID` returns `ErrTaskForbidden` for another user's row, which leaks that the row exists (§4). Also no: offset pagination with `COUNT`, and error prefixes like `"TaskUseCase - Create - uc.repo.Store: %w"` (§1). |

Also read: the golang-standards layout README says it is "NOT an official standard defined by the core Go dev team" ([project-layout](https://github.com/golang-standards/project-layout)). The official guidance is [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout), which puts server logic in `internal/` and commands in `cmd/`. Our layout already does that, so there is no action.

---

## 1. Error handling across layers

**Rules**
1. **Three kinds of error, chosen by what the caller needs:**
   - **Sentinel per entity** for expected outcomes the caller branches on, e.g. `ErrUserNotFound` or `ErrUserEmailTaken`. Uber's table says: if callers must match and the message is static, use a top-level `var` with `errors.New` ([uber#error-types](https://github.com/uber-go/guide/blob/master/style.md#error-types)). Google calls unparameterized globals "the simplest structured errors" ([google#error-structure](https://google.github.io/styleguide/go/best-practices#error-structure)).
   - **Typed error** only when the caller needs dynamic data. Our case is domain validation that reports several fields: `entities.ValidationError{Fields []FieldError}`. Uber: matching plus a dynamic message means a custom type ([uber#error-types](https://github.com/uber-go/guide/blob/master/style.md#error-types)). Google: present extra data "structurally", like `os.PathError` ([google#error-structure](https://google.github.io/styleguide/go/best-practices#error-structure)). Give it `Unwrap() error` when it refines a sentinel ([go1.13-errors](https://go.dev/blog/go1.13-errors#examining-errors-with-is-and-as)).
   - **Everything else is opaque**: wrap it and let the mapper return 500.
2. **Wrap only to add context the caller lacks.** Use `fmt.Errorf("insert user: %w", err)`. Leave out "failed to" and "unable to" ([uber#error-wrapping](https://github.com/uber-go/guide/blob/master/style.md#error-wrapping)). Return the error as-is when there is nothing to add (same URL). Error strings are lowercase with no trailing punctuation ([CodeReviewComments#error-strings](https://go.dev/wiki/CodeReviewComments#error-strings)). Put `%w` at the end ([google#placement-of-w](https://google.github.io/styleguide/go/best-practices#placement-of-w-in-errors)). Do not stack layer and method names like evrone's `"TaskUseCase - Create - uc.repo.Store: %w"`; that is the redundant annotation Google warns against ([google#adding-information](https://google.github.io/styleguide/go/best-practices#adding-information-to-errors)).
3. **Repositories translate and never leak driver errors as domain errors.** Map `pgx.ErrNoRows` and constraint violations to sentinels (§3.6). Wrap unknown pgx errors with `%w` so the mapper can still detect `context.DeadlineExceeded`. Handlers never import pgx, so wrapping exposes nothing that a handler can depend on (judgment). The Go blog's rule "do not wrap ... when doing so would expose implementation details" ([go1.13-errors#whether-to-wrap](https://go.dev/blog/go1.13-errors#whether-to-wrap)) is met by an import ban, not by `%v` (judgment; see §12 depguard).
4. **Handle once: log at one place only.** "The caller should not ... log the error and then return it" ([uber#handle-errors-once](https://github.com/uber-go/guide/blob/master/style.md#handle-errors-once)).
   - API: only the central problem+json mapper logs. It logs at ERROR for 5xx with `request_id`, and does not log 4xx at error level.
   - Worker: only the job runner logs.
   - Services and repositories never log an error they return.
5. **Match with `errors.Is` / `errors.AsType`, never on strings** ([google#error-structure](https://google.github.io/styleguide/go/best-practices#error-structure), [go1.13-errors](https://go.dev/blog/go1.13-errors#examining-errors-with-is-and-as)).
6. **No panics as control flow.** "Code running in production must avoid panics" ([uber#dont-panic](https://github.com/uber-go/guide/blob/master/style.md#dont-panic)). Fiber's recover middleware sends panics to the central ErrorHandler ([recover](https://docs.gofiber.io/middleware/recover)). `os.Exit` and `log.Fatal` belong only in `main` ([uber#exit-in-main](https://github.com/uber-go/guide/blob/master/style.md#exit-in-main)).
7. **Errors that carry data, e.g. which field conflicted.** The default is a sentinel per conflict (`ErrUserEmailTaken`) and a mapper table that adds the field name. This keeps one kind of expected error and keeps the JSON field names in the transport layer (judgment). RFC 9457 allows extension members such as an `errors` list ([RFC 9457 §3.2](https://www.rfc-editor.org/rfc/rfc9457.html)).

**Mapper shape** (in `internal/adapters/http`):

```go
type errorMapping struct {
	target error
	status int
	code   string
	field  string
}

var domainErrors = []errorMapping{
	{entities.ErrUserNotFound, fiber.StatusNotFound, "user_not_found", ""},
	{entities.ErrUserEmailTaken, fiber.StatusConflict, "email_taken", "email"},
}

func (m *ErrorMapper) Handle(c fiber.Ctx, err error) error {
	for _, dm := range domainErrors {
		if errors.Is(err, dm.target) {
			return m.write(c, dm.status, dm.code, fieldErrors(dm.field, dm.code))
		}
	}
	if verrs, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return m.write(c, fiber.StatusUnprocessableEntity, "validation_failed", fromValidator(verrs))
	}
	if derr, ok := errors.AsType[entities.ValidationError](err); ok {
		return m.write(c, fiber.StatusUnprocessableEntity, "validation_failed", fromDomain(derr))
	}
	if ferr, ok := errors.AsType[*fiber.Error](err); ok {
		return m.write(c, ferr.Code, "http_error", nil)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		m.log.Warn("request deadline exceeded", zap.Error(err), zap.String("request_id", requestid.FromContext(c)))
		return m.write(c, fiber.StatusServiceUnavailable, "timeout", nil)
	}
	m.log.Error("request failed", zap.Error(err), zap.String("request_id", requestid.FromContext(c)))
	return m.write(c, fiber.StatusInternalServerError, "internal", nil)
}
```

- A test must assert that every exported `Err*` in `entities` has a row in `domainErrors` (judgment; §11).
- A 5xx body is generic. Do not expose stack traces in 500 responses ([OWASP REST](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)).

**Conflicts**
- None with our conventions. "Return errors unchanged to a central mapper" is exactly "handle once."
- The `wrapcheck` linter conflicts with returning errors unchanged from handlers; see §12.

---

## 2. Context: timeouts, cancellation, graceful shutdown

**Key fact: Fiber v3 gives handlers no cancellation by default.**
- `fiber.Ctx` implements `context.Context` "as a context that can never be canceled" ([ctx](https://docs.gofiber.io/api/ctx)).
- `c.Context()` returns whatever `SetContext` stored, or `context.Background()`. It is "safe to use after the handler completes" (same URL).
- "The default Context() is not canceled when the app shuts down" (same URL).
- This differs from net/http, whose request context is cancelled when the client disconnects ([net/http#Request.Context](https://pkg.go.dev/net/http#Request.Context)).

**Rules**
1. **Use one request-deadline middleware, registered early.** Every service and pgx call then inherits a deadline:

   ```go
   func RequestContext(timeout time.Duration) fiber.Handler {
   	return func(c fiber.Ctx) error {
   		ctx, cancel := context.WithTimeout(c.Context(), timeout)
   		defer cancel()
   		c.SetContext(ctx)
   		return c.Next()
   	}
   }
   ```

   - Handlers pass `c.Context()` to services, never `c` itself. Passing `c` "carries no cancellation" ([ctx](https://docs.gofiber.io/api/ctx)).
   - Prefer this over Fiber's `timeout` middleware (judgment). That middleware runs the handler in a goroutine, "abandons" it on timeout and returns 503 ([timeout](https://docs.gofiber.io/middleware/timeout)). It adds a goroutine per request and lets the handler outlive its response.
   - All our I/O (pgx, HTTP clients) honours the context deadline, so cooperative cancellation is enough (judgment).
2. **Per-query timeouts are the exception.**
   - Queries inherit the request deadline.
   - Add `context.WithTimeout` only around a query that is known to be slow and has a tighter budget.
   - A cancelled context makes pgx return immediately, and "in most circumstances" pgx also closes the connection ([pgconn](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn)). Frequent client-side timeouts therefore churn the pool.
3. **Add a server-side backstop.**
   - Set `statement_timeout` and `idle_in_transaction_session_timeout` as session defaults through `ConnConfig.RuntimeParams` ([pgconn.Config](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn)).
   - `idle_in_transaction_session_timeout` ensures "idle sessions do not hold locks" ([runtime-config-client](https://www.postgresql.org/docs/current/runtime-config-client.html)).
   - Values (judgment): `statement_timeout` = 2–3× the request timeout, so the server aborts runaways the client failed to cancel. `idle_in_transaction_session_timeout` = 60s.
4. **Context rules.**
   - `ctx` is the first parameter and is never stored in a struct ([context](https://pkg.go.dev/context), [CodeReviewComments#contexts](https://go.dev/wiki/CodeReviewComments)).
   - Context values carry only request-scoped data that transits APIs: request ID, trace span, and the transaction (§3.2). Never use them for optional parameters ([context](https://pkg.go.dev/context)).
   - Never put the **actor** in context for the service to read. Pass it in the Input struct (§4).
5. **Work that must outlive the request or a shutdown signal** uses `context.WithoutCancel(ctx)` (Go 1.21+) plus its own `WithTimeout`. Typical cases: acking a job, writing a final status ([context](https://pkg.go.dev/context)).

**Graceful shutdown: API (`cmd/api`)**
- Use the Uber `run() error` pattern: `main` calls `run`, prints the error and calls `os.Exit(1)` once ([uber#exit-once](https://github.com/uber-go/guide/blob/master/style.md#exit-in-main)).
- Use `signal.NotifyContext` and defer `stop()` ([os/signal](https://pkg.go.dev/os/signal#NotifyContext)).
- Run `Listen` in a goroutine when shutting down manually ([whats_new](https://docs.gofiber.io/whats_new)).
- `ShutdownWithContext` closes the listeners, then waits for in-flight handlers until the context expires. It does not close connections that are still active ([api/fiber](https://docs.gofiber.io/api/fiber)).

```go
func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, cleanup, err := InitializeAPI(ctx)
	if err != nil {
		return fmt.Errorf("initialize api: %w", err)
	}
	defer cleanup()

	listenErr := make(chan error, 1)
	go func() { listenErr <- srv.App.Listen(srv.Config.HTTP.Addr) }()

	select {
	case err := <-listenErr:
		return err
	case <-ctx.Done():
	}

	srv.Ready.Store(false)
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), srv.Config.HTTP.ShutdownTimeout)
	defer cancel()
	return srv.App.ShutdownWithContext(shutdownCtx)
}
```

- Order (judgment):
  1. Flip readiness to 503.
  2. Shut down Fiber and drain in-flight requests.
  3. The Wire `cleanup` closes the pgx pool, flushes OTel and calls `logger.Sync()`.
- `pool.Close` blocks until connections are returned ([pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool)), so close it after the drain.
- Timeouts (judgment): `ShutdownTimeout` > `RequestTimeout`, and the orchestrator's stop grace period > `ShutdownTimeout`. Defaults: 10s request, 15s shutdown, 20s `stop_grace_period` in compose.
- Set a non-zero `ReadTimeout`. Fiber's defaults are 0 (unlimited), and the docs recommend a non-zero value so idle connections don't stall shutdown ([api/fiber](https://docs.gofiber.io/api/fiber)).

**Graceful shutdown: worker (`cmd/worker`)**
- Use `errgroup.WithContext(signalCtx)` with one goroutine per consumer loop. Each loop `select`s on `ctx.Done()` between jobs.
- The derived context is cancelled on the first error or when `Wait` returns ([errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)).
- Each job gets `context.WithTimeout(context.WithoutCancel(ctx), jobTimeout)`, so a SIGTERM lets the current job finish within its budget instead of aborting mid-write (judgment).
- After `Wait` returns, close the queue client, then the pool.

---

## 3. Database (pgx v5, raw SQL, goose)

### 3.1 Pool settings

Defaults: `MaxConns` is the greater of 4 and `runtime.NumCPU()`. `MaxConnLifetime` is 1h, `MaxConnIdleTime` is 30m and `HealthCheckPeriod` is 1m. `MinConns` and `MaxConnLifetimeJitter` are 0 ([pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool)).

```go
pcfg, err := pgxpool.ParseConfig(cfg.DB.DSN)
if err != nil {
	return nil, fmt.Errorf("parse db config: %w", err)
}
pcfg.ConnConfig.Password = cfg.DB.Password.Reveal()
pcfg.MaxConns = cfg.DB.MaxConns
pcfg.MinConns = cfg.DB.MinConns
pcfg.MaxConnLifetime = time.Hour
pcfg.MaxConnLifetimeJitter = 5 * time.Minute
pcfg.MaxConnIdleTime = 15 * time.Minute
pcfg.ConnConfig.RuntimeParams["application_name"] = cfg.AppName
pcfg.ConnConfig.RuntimeParams["statement_timeout"] = cfg.DB.StatementTimeout
pcfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "60s"
pool, err := pgxpool.NewWithConfig(ctx, pcfg)
```

- **Set `MaxConns` explicitly** (judgment). Keep `(api replicas × api MaxConns) + (worker replicas × worker MaxConns)` below the server's `max_connections`, minus headroom for migrations and admin sessions.
- Set jitter so connections don't all recycle at once (judgment).
- After creating the pool, `Ping` it once with a 5s timeout and fail startup on error. The readiness probe also calls `pool.Ping` ([pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool)).
- Keep the DSN password-free and set the password from the secret. The DSN can then be logged or shown in errors without leaking it, since connection strings must not be logged ([OWASP Logging](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)).
- **Production TLS: `sslmode=verify-full`.** The default is `prefer` ([pgconn](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn)), and a 2026 advisory (GHSA-w722-7wvf-5whx) covered `verify-ca` without a root certificate ([CHANGELOG](https://github.com/jackc/pgx/blob/master/CHANGELOG.md)).
- **Pin pgx ≥ v5.14.1.** Three simple-protocol SQL injection advisories were fixed during 2026 (GHSA-j38q-h3ph-jjpq in 5.12.0, GHSA-xj8m-whmx-jxhc in 5.14.0, GHSA-m6r9-8553-h4xj in 5.14.1) ([advisories](https://github.com/jackc/pgx/security/advisories)).
- `pgxpool.New2` is "recommended instead" of `New`, but it is "not yet covered by semantic version guarantees" ([pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool)). Use `NewWithConfig` for now (judgment).

### 3.2 Transaction boundaries (`Transactor.WithinTx`)

- **The use case is the transaction boundary.** A service method calls `WithinTx` around the ports that must commit together. Repositories never begin transactions (judgment, consistent with our convention).
- Implementation: `pgx.BeginFunc` commits on nil and rolls back on error, and `Rollback` "is safe to call even if the tx is already closed" ([pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)).
- **Nested `WithinTx` joins the outer transaction instead of creating a savepoint** (judgment). pgx can do savepoints ("pseudo nested transactions", same URL). Joining makes the outer use case own atomicity, and an inner use case can be composed without surprises.

```go
type txKey struct{}

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func Conn(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}
```

Rules inside a transaction:
- **No network side effects** such as sending mail or publishing to the queue.
  - Write an outbox or job row in the same transaction, and let the worker deliver it (judgment).
  - Otherwise a rollback leaves an email sent for a user that doesn't exist.
- **Never fan out goroutines that share the transaction.** `pgx.Conn` "is not safe for concurrent usage" ([pgx#Conn](https://pkg.go.dev/github.com/jackc/pgx/v5)), and a `pgx.Tx` is one connection.
- **Read-modify-write uses `SELECT ... FOR UPDATE`** inside `WithinTx`. ThreeDots' UpdateFn loads the row this way inside its transaction ([db-transactions](https://threedots.tech/post/database-transactions-in-go/)).
- Keep transactions short. `idle_in_transaction_session_timeout` (§2) kills forgotten ones.

**Conflict: sources disagree with context-carried transactions.**
- ThreeDotsLabs: passing the transaction "through the Context" "only masks the root issue" ([db-transactions](https://threedots.tech/post/database-transactions-in-go/)). They also call it "a bit magical, not explicit, and slow in some cases" ([repository-pattern](https://threedots.tech/post/repository-pattern-in-go/)). Their preferred design is repository-owned transactions through UpdateFn.
- ardanlabs also stores the tx in context, but injects it explicitly into stores with `NewWithTx(tx)`.
- We keep `WithinTx`, because it is fixed and it composes across repositories. Guardrails (judgment):
  - `database.Conn(ctx, pool)` is the only way a repository reaches the database. A lint rule bans `pool.Query`, `pool.Exec` and `pool.QueryRow` in repository files (§12).
  - Every repository has an integration spec proving a write inside a failed `WithinTx` is rolled back.
  - `txKey` is unexported in `internal/adapters/database`.

### 3.3 Keyset pagination with UUID v7

**Facts**
- OFFSET makes the database read and discard the skipped rows, and pages drift when rows are inserted ([no-offset](https://use-the-index-luke.com/no-offset)).
- The seek method needs a deterministic order with a unique tiebreaker, using `(a, b) < (x, y)` and a matching index ([fetch-next-page](https://use-the-index-luke.com/sql/partial-results/fetch-next-page)).
- A row comparison that hits a NULL is unknown ([row-wise comparison](https://www.postgresql.org/docs/current/functions-comparisons.html)), so sort columns must be `NOT NULL`.
- `google/uuid.NewV7` is monotonic within a process. `getV7Time` guarantees each value is greater than "any previous call", with a 12-bit sub-millisecond sequence under a mutex ([source](https://github.com/google/uuid/blob/master/version7.go)).
- RFC 9562 does not order UUIDs from independent generators within the same millisecond ([RFC 9562 §6.2](https://www.rfc-editor.org/rfc/rfc9562.html)).
- PostgreSQL 18 added `uuidv7()` ([PG18 release notes](https://www.postgresql.org/docs/18/release-18.html)).

**Rules**
- **Generate IDs in the application with `uuid.NewV7()`** when the entity is constructed. The entity has its ID before insert, and the order is stable within one process. Do not mix this with a DB default `uuidv7()` (judgment).
- **For "newest first", the cursor is the `id` alone.**
  - Keyset correctness needs only a unique total order, which v7 IDs give.
  - With several replicas, order within one millisecond may not match creation order exactly. That is harmless for paging, because there are no skips or duplicates (judgment).
- **For any other sort**, use a NOT NULL sort column plus `id`, and a composite index that leads with the owner column.
- **Fetch `limit+1` rows** to compute `has_more`. The cursor is opaque: base64url of the last row's sort key and id. Validate `limit` in the DTO (`min=1,max=100`).
- **Use two SQL constants (first page and next page)** instead of `($2 IS NULL OR id < $2)`. They are clearer, and each gets its own cached plan (judgment).
- No `COUNT(*)` total by default (judgment). It costs a full scan of the filtered set, and evrone's `List` runs one on every request.

```sql
SELECT id, owner_id, title, created_at
FROM notes
WHERE owner_id = $1 AND id < $2
ORDER BY id DESC
LIMIT $3;

SELECT id, owner_id, title, created_at
FROM notes
WHERE owner_id = $1 AND (title, id) > ($2, $3)
ORDER BY title, id
LIMIT $4;
```

Indexes: `(owner_id, id)` and `(owner_id, title, id)`. A B-tree can be scanned backward, so `id DESC` needs no separate index (judgment).

Security:
- UUIDs "MUST NOT be used as security capabilities", and v7 shows creation order ([RFC 9562 §8](https://www.rfc-editor.org/rfc/rfc9562.html)).
- Password-reset and API tokens come from `crypto/rand`, never from IDs.

### 3.4 Avoiding N+1

- For a batch of IDs, use `WHERE id = ANY($1)` with a Go slice. "Bare IN $1 is invalid SQL" ([pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)).
- Port methods take slices: `ListByOwnerIDs(ctx, ids []uuid.UUID)`. The service loads the page, collects the child keys, makes one call and stitches the results in memory (judgment).
- Several different queries in one round trip go in a `pgx.Batch`. A batch runs in an implicit transaction unless it has explicit transaction control, and `BatchResults` must be closed before the connection is reused ([pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)).
- A 1:1 relation is a `JOIN`. Use `json_agg` only for read models that are rendered as-is (judgment).

### 3.5 Scanning and NULL handling

- Scan into an **unexported row struct in `internal/adapters/database`** with `db` tags. Use `pgx.CollectRows(rows, pgx.RowToStructByName[userRow])`, and `CollectExactlyOneRow` for single rows, which returns `ErrNoRows` or `ErrTooManyRows` ([pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)). Then map the row to the entity.
  - Entities carry no `db` or `json` tags. Separate API, DB and domain models; "Duplication removes coupling" ([anti-patterns](https://threedots.tech/post/common-anti-patterns-in-go-web-applications/)).
  - `Collect*` closes rows and checks `rows.Err()`, which removes the class of bugs `sqlclosecheck` and `rowserrcheck` catch (judgment).
- A **nullable column maps to a pointer field** in the row struct (`*string`, `*time.Time`). pgx supports "NULL mapping to pointer to pointer" ([README](https://github.com/jackc/pgx/blob/master/README.md)). Keep `pgtype.*` out of `internal/core` (judgment).
- **Prefer `NOT NULL` with a default** in the schema. Each nullable column must have a domain meaning, such as `deleted_at` or `verified_at` (judgment).

### 3.6 Constraint error mapping

```go
func mapPgError(err error, notFound error, constraints map[string]error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		if mapped, ok := constraints[pgErr.ConstraintName]; ok {
			return mapped
		}
	}
	return err
}

var userConstraints = map[string]error{
	"users_email_key":     entities.ErrUserEmailTaken,
	"users_org_id_fkey":   entities.ErrOrganizationNotFound,
	"users_status_check":  entities.ErrUserInvalidStatus,
}
```

- Use `errors.As` into `*pgconn.PgError` and read `Code` and `ConstraintName` ([pgx wiki: Error Handling](https://github.com/jackc/pgx/wiki/Error-Handling), [pgconn#PgError](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn#PgError)).
- Keying on the constraint name covers unique (23505), foreign key (23503) and check (23514) violations at once. To branch on the code, use the constants in `github.com/jackc/pgerrcode` ([README](https://github.com/jackc/pgx/blob/master/README.md)).
- ardanlabs maps 23505 to a generic sentinel and lets the business layer pick a domain error (`business/sdk/sqldb/sqldb.go`). Our map does it in one step (judgment).
- **Name every constraint explicitly in migrations** (`CONSTRAINT users_email_key UNIQUE (email)`). The mapping key is then stable and reviewable (judgment).
- `UPDATE` or `DELETE ... WHERE id = $1 AND owner_id = $2` that affects 0 rows returns the not-found sentinel. Check `CommandTag.RowsAffected()`.

### 3.7 Safe migrations (goose)

goose facts:
- Each migration runs in its own transaction by default.
- `-- +goose NO TRANSACTION` at the top of the file applies to both Up and Down. Without a transaction, statements commit one by one, so keep such a file to **one statement per direction** ([transactions](https://pressly.github.io/goose/concepts/transactions/), [annotations](https://pressly.github.io/goose/reference/annotations/)).
- The goose CLI takes no lock. The Go provider can use `lock.NewPostgresSessionLocker` with `WithSessionLocker` ([locking](https://pressly.github.io/goose/run/locking/)).

| Operation | Risk | Safe pattern |
|---|---|---|
| `CREATE INDEX` | Blocks writes for the whole build ([create-index](https://www.postgresql.org/docs/current/sql-createindex.html)) | Use `CREATE INDEX CONCURRENTLY` in a `NO TRANSACTION` file. It cannot run in a transaction block (same URL). A failed run leaves an INVALID index: `DROP INDEX CONCURRENTLY IF EXISTS`, then rerun. Don't use `IF NOT EXISTS` on the create, because an invalid index would satisfy it ([zero-downtime](https://pressly.github.io/goose/guides/zero-downtime/)). |
| `ADD COLUMN ... DEFAULT <volatile>` | Rewrites the table ([alter-table](https://www.postgresql.org/docs/current/sql-altertable.html)) | A non-volatile default does not rewrite (same URL). For a volatile value, add the column nullable, backfill in batches, then set the default. |
| `SET NOT NULL` | Full scan under ACCESS EXCLUSIVE | 1) `ADD CONSTRAINT x CHECK (col IS NOT NULL) NOT VALID`. 2) `VALIDATE CONSTRAINT x`, which takes SHARE UPDATE EXCLUSIVE. 3) `SET NOT NULL`, which skips the scan because a valid CHECK proves it. 4) Drop the CHECK ([alter-table](https://www.postgresql.org/docs/current/sql-altertable.html), [strong_migrations](https://github.com/ankane/strong_migrations)). On PG18+, NOT NULL constraints can also be added `NOT VALID` ([PG18 notes](https://www.postgresql.org/docs/18/release-18.html)). |
| `ADD FOREIGN KEY` / `CHECK` | Scans while holding locks that block writes | Add it `NOT VALID`, then run `VALIDATE CONSTRAINT` in a **separate** migration ([alter-table](https://www.postgresql.org/docs/current/sql-altertable.html), [strong_migrations](https://github.com/ankane/strong_migrations)). |
| `ADD UNIQUE` | Builds an index under lock | `CREATE UNIQUE INDEX CONCURRENTLY`, then `ADD CONSTRAINT ... UNIQUE USING INDEX` ([alter-table](https://www.postgresql.org/docs/current/sql-altertable.html)). |
| Change column type | Rewrites the table and its indexes | Expand/contract: add the new column, dual-write, backfill, switch reads, then drop the old column in a later release ([strong_migrations](https://github.com/ankane/strong_migrations)). |
| Rename / drop column | Breaks running code | Deploy code that stops using the column first, then drop it in a later migration ([strong_migrations](https://github.com/ankane/strong_migrations)). |
| Any `ALTER TABLE` | A waiting ACCESS EXCLUSIVE lock queues every later query behind it ([zero-downtime](https://pressly.github.io/goose/guides/zero-downtime/)) | Put `SET LOCAL lock_timeout = '5s';` first in transactional migrations ([zero-downtime](https://pressly.github.io/goose/guides/zero-downtime/), [lock_timeout](https://www.postgresql.org/docs/current/runtime-config-client.html)), and retry the deploy on timeout. |
| `json` column | No equality operator | Use `jsonb` ([strong_migrations](https://github.com/ankane/strong_migrations)). |

```sql
-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY notes_owner_id_id_idx ON notes (owner_id, id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS notes_owner_id_id_idx;
```

```sql
-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE users ADD CONSTRAINT users_email_not_null CHECK (email IS NOT NULL) NOT VALID;

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_not_null;
```

- `SET LOCAL` has no effect outside a transaction.
- `CREATE INDEX CONCURRENTLY` takes SHARE UPDATE EXCLUSIVE, which does not block reads or writes ([explicit-locking](https://www.postgresql.org/docs/current/explicit-locking.html)). It waits for older transactions instead, so a lock timeout matters less there.
- **Run migrations as a separate one-shot step** (a compose `migrate` service or a deploy job), not on API startup (judgment). Running them on startup races between replicas, and the goose CLI has no lock.
- If migrations ever run from Go, use the session locker. Do not limit the pool to one connection, because a no-tx Go migration needs a second one ([locking](https://pressly.github.io/goose/run/locking/)).

---

## 4. Authorization placement and ownership

**Rules**
1. **Authentication runs in HTTP middleware.**
   - It verifies the token: `iss`, `aud` and `exp`, and rejects `alg: none` ([OWASP REST](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)).
   - It stores a `Principal{UserID, Roles}` in Fiber locals.
   - Route groups are **deny by default**: the auth middleware is on the root API group, and public routes are listed explicitly ([OWASP Authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html): "deny access by default").
2. **Coarse role gates** like `admin only` may also be route middleware, as defense in depth. ardanlabs does this with route rules (`app/sdk/mid/authorize.go`).
3. **The service is the authority.**
   - The handler copies `principal.UserID` into `Input.ActorID`.
   - The service decides, and the worker and any future CLI get the same checks.
   - wild-workouts and evrone both pass the user explicitly to the use case ([clean-architecture](https://threedots.tech/post/introducing-clean-architecture/); evrone `internal/usecase/task/task.go`).
   - Permissions must be checked on every request; checking "just the majority of requests is insufficient" ([OWASP Authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)).
4. **Ownership is enforced in SQL, not by fetch-then-compare.**
   - Port methods for owned rows take the owner: `GetByID(ctx, ownerID, id)`, `Update(ctx, ownerID, note)`, `ListByOwner(ctx, ownerID, page)`.
   - Every query has `AND owner_id = $n`. This is OWASP's `findByIdAndOwnerId` pattern ([OWASP IDOR](https://cheatsheetseries.owasp.org/cheatsheets/Insecure_Direct_Object_Reference_Prevention_Cheat_Sheet.html)), and evrone does it for Update, Delete and List.
   - A row owned by someone else is **not found**: return `ErrNoteNotFound`, which maps to 404. When existence is sensitive, OWASP says to "map both cases to the same public response, such as a 404" (same URL). evrone's `GetByID` returns `ErrTaskForbidden` (403), which leaks existence. Don't copy it.
5. **Admin or cross-tenant reads get separate, explicitly named port methods** (`GetByIDAsAdmin`), used only by admin use cases that check the role first. The owner-scoped method stays the default (judgment).
6. **Tests.** Every owned resource gets a two-user spec: user B can't read, update, delete or list user A's rows ([OWASP IDOR](https://cheatsheetseries.owasp.org/cheatsheets/Insecure_Direct_Object_Reference_Prevention_Cheat_Sheet.html)). Run it at the integration level against real SQL (§11).

**Conflicts.** None. Postgres row-level security would be a further backstop. It needs `SET LOCAL` of the user per transaction with pooling, so leave it out of the reference (judgment).

---

## 5. Validation split: DTO tags vs domain invariants

**Facts**
- In Fiber v3 the validator plugs in through `fiber.Config{StructValidator: v}` (`Validate(out any) error`). It runs after a successful `c.Bind()` into a struct ([bind](https://docs.gofiber.io/api/bind)).
- **The validation error is not wrapped in `BindError`, so the default handler returns 500** (same URL). Our mapper must map `validator.ValidationErrors` to 422 (§1).
- `validator.New(validator.WithRequiredStructEnabled())` and `RegisterTagNameFunc` exist ([validator](https://pkg.go.dev/github.com/go-playground/validator/v10)). Register a tag-name func that returns the `json` tag, so errors name the API field.

**Rules**
- **DTO tags check that the input has the right shape and size**:
  - `required` and presence
  - `max=` on every string and slice, to cap memory and work
  - format: `email`, `uuid`, `oneof=`
  - paging bounds
  - These rules are cheap, transport-specific, and reject input before the service runs.
- **Entities check meaning**:
  - state transitions (`Activate() (User, error)`)
  - cross-field invariants (`EndsAt` after `StartsAt`)
  - normalization (lower-casing email)
  - anything that must hold no matter which adapter calls the service (judgment)
  - ThreeDots: validation belongs in the application or domain layer, through constructors ([anti-patterns](https://threedots.tech/post/common-anti-patterns-in-go-web-applications/), [ddd-lite](https://threedots.tech/post/ddd-lite-in-go-introduction/)).
- **Uniqueness lives in the database constraint**, mapped to a sentinel (§3.6). Never "check then insert" (judgment: the check races).
- **Each rule has one owner** (judgment):
  - If a rule must hold for worker or CLI input, it lives in the entity.
  - The DTO may repeat only size limits and presence.
  - Example: email format. The DTO has `required,max=254`. `entities.NewEmail` parses and normalizes, and is authoritative.
- **Construction goes through `entities.NewX(...) (X, error)`** for new aggregates. Repositories rehydrate with struct literals, because data from the DB is already valid (judgment).

**Conflict.**
- ThreeDots keeps fields private so an invalid entity cannot be built ([ddd-lite](https://threedots.tech/post/ddd-lite-in-go-introduction/)).
- Our entities are value types with exported fields and `WithX` copies, so the compiler can't enforce invariants.
- Mitigation (judgment): services must create entities only through `NewX` and change them only through transition methods. Each entity's unit specs cover every invariant. A code-review checklist item flags `entities.X{...}` literals outside `internal/adapters/database` and tests.

---

## 6. Use-case design

**Rules**
- **One file per use case** (`register.go` + `register_test.go`), each a method on the service struct.
  - This matches ThreeDots' one handler per command per file ([basic-cqrs](https://threedots.tech/post/basic-cqrs-in-go/)).
  - They note that a separate type per handler makes test dependencies easier. Our per-file split gets most of that benefit.
- **Split a service when** (judgment):
  - it holds more than about 6 ports,
  - two groups of use cases share no ports, or
  - test setup has to build mocks the use case under test never calls.
  - Split along aggregates (`UserService`, `SessionService`), not technical layers. Each split gets its own Wire provider set.
  - Google style also warns against one huge package or file ([google best-practices](https://google.github.io/styleguide/go/best-practices)).
- **Input structs**:
  - `RegisterInput{ActorID uuid.UUID; Email string; Password string}`.
  - Use plain or domain types, with **no `json` or `validate` tags**; those belong to the DTO.
  - ThreeDots commands use domain-defined types ([basic-cqrs](https://threedots.tech/post/basic-cqrs-in-go/)).
- **Outputs**:
  - **Commands return the entity** (or only `error`).
  - **Queries that join or aggregate return read models**: a struct in `entities` (e.g. `NoteListItem`) from a query port, not an entity made to fit. ThreeDots query output types are separate from domain types ([basic-cqrs](https://threedots.tech/post/basic-cqrs-in-go/)).
  - Never return DB row structs.
  - **Handlers always map to a response DTO.** Entities are never serialized directly; they have no `json` tags.
- **Ports**: keep them small and per aggregate (`UserRepository`, `NoteRepository`, `Mailer`), not one `Store` (judgment). The Go wiki says to define interfaces where they are used, not "for mocking" on the implementer's side ([CodeReviewComments#interfaces](https://go.dev/wiki/CodeReviewComments)).

**Conflict.**
- ThreeDots has no shared ports package; interfaces sit "close to where they're used" ([clean-architecture](https://threedots.tech/post/introducing-clean-architecture/)).
- Our `internal/core/ports` is still on the consumer side: core owns it and adapters implement it. Keep it, but don't let it become a single giant interface (judgment).
- HTTP handlers depend on services through small interfaces declared in `internal/adapters/http`. That is the consumer side, per our convention, and it lets handler specs mock services.

---

## 7. Configuration and secrets

**Facts (caarlos0/env v11)**
- `env.ParseAs[T]()` exists, as do `required` and `notEmpty` and the `RequiredIfNoDef` option. Errors aggregate into `AggregateError` ([README](https://github.com/caarlos0/env), [pkg.go.dev](https://pkg.go.dev/github.com/caarlos0/env/v11)).
- `time.Duration` and `url.URL` are supported.
- `file`: the variable holds a **path**, and the file's contents become the value.
- `unset`: clears the variable after reading.
- Caveat: a variable that is set but empty falls back to `envDefault`, and `required` and `notEmpty` don't catch that when a default exists ([README](https://github.com/caarlos0/env)).
- **The library has no redaction support** (same pages).

**Rules**
- `configs.Config` is parsed **once** in `main` (or a Wire provider) with `env.ParseAs[configs.Config]()`. Sub-structs (`configs.HTTP`, `configs.DB`) are provided to the adapters that need them. Nothing else reads `os.Getenv` (judgment).
- Then call `cfg.Validate()` for cross-field rules (e.g. `ShutdownTimeout > RequestTimeout`), and fail startup on error.
- **Secrets come from files, not environment variables.**
  - OWASP: "Avoid passing secrets through environment variables where feasible" ([OWASP Secrets](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)).
  - Compose mounts secrets at `/run/secrets/<name>` ([compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)).
  - Use the `_FILE` naming that official images use (same URL): `env:"DB_PASSWORD_FILE,file,required"`.
- **A `Secret` type redacts itself.**
  - Implement `String()` and `MarshalText()` returning `[REDACTED]`, plus `Reveal()`.
  - Trim the trailing newline in `UnmarshalText`. The docs don't say whether `file` trims it, so cover it with a unit spec (judgment).
  - Never log the config struct whole (judgment).
- Secrets rotate by restarting the workload. A delivered file update doesn't refresh a credential the process has cached ([OWASP Secrets](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)).

```go
type DB struct {
	DSN              string `env:"DSN,required"`
	Password         Secret `env:"PASSWORD_FILE,file,required"`
	MaxConns         int32  `env:"MAX_CONNS" envDefault:"10"`
	MinConns         int32  `env:"MIN_CONNS" envDefault:"0"`
	StatementTimeout string `env:"STATEMENT_TIMEOUT" envDefault:"30s"`
}

type Config struct {
	AppName string `env:"APP_NAME,required"`
	HTTP    HTTP   `envPrefix:"HTTP_"`
	DB      DB     `envPrefix:"DB_"`
}
```

---

## 8. Logging and minimal observability

**Logging rules**
- Use `*zap.Logger` (not Sugar) in request paths. The README recommends `Logger` where "every allocation matter[s]" and the sugared logger elsewhere ([zap](https://pkg.go.dev/go.uber.org/zap)).
- `NewProduction` gives JSON to stderr at Info level, sampling at 100:100, and stacktraces at Error. **Sampling drops repeated messages** ([zap FAQ](https://github.com/uber-go/zap/blob/master/FAQ.md)). Keep it, and keep messages constant so that sampling groups correctly.
- Put variable data in fields, not in the message (judgment).
- Call `defer logger.Sync()` in `main` ([zap](https://pkg.go.dev/go.uber.org/zap)).
- **Write one access-log line per request** from middleware, after `c.Next()`. Fields:
  - `request_id`
  - `method`
  - `route`: the template, e.g. `/v1/notes/:id`, not the raw path
  - `status`
  - `duration_ms`
  - `bytes_out`
  - `user_id` when authenticated
  - `trace_id` when tracing is on (judgment)
- **Request ID**:
  - Use Fiber's `requestid` middleware. The header is `X-Request-ID`, the generator is `utils.SecureToken`, and the ID is read with `requestid.FromContext(c)`.
  - It reuses a valid incoming header ([requestid](https://docs.gofiber.io/middleware/requestid)), so the ID is client-controlled. Use it for correlation, never for security decisions (judgment).
  - Copy it with `strings.Clone` before it outlives the handler (same URL).
  - Put it into `c.Context()` in the request-context middleware, so the worker job enqueued by this request carries it (judgment).
- **Services don't log** (§1). If a use case degrades gracefully and must record it, inject a logger port. Never use a global logger (judgment).
- **Never log** ([OWASP Logging](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)):
  - passwords
  - session IDs and access tokens, so no `Authorization` or `Cookie` headers
  - encryption keys and secrets
  - database connection strings
  - sensitive PII and government IDs
  - payment data
  - Also, by default (judgment): request and response bodies, email addresses, and full query strings.
  - Sanitize CR/LF (same URL). zap's JSON encoder escapes them; never use a console encoder in production (judgment).

**Observability: worth including at small scale, behind a config flag** (judgment)
- Traces plus one latency histogram answer "which request is slow and is it the database" at almost no code cost. evrone ships exactly this stack (`go.mod`).
- **Smallest useful version:**
  1. **SDK setup** in one provider function. It builds `resource.New(ctx, resource.WithFromEnv())`, which reads `OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES`. It also builds a TracerProvider with a batch span processor and an OTLP exporter, and a MeterProvider with a periodic reader and an OTLP exporter. It sets the propagator to `propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})`. It returns a shutdown func that Wire's cleanup calls ([getting-started](https://opentelemetry.io/docs/languages/go/getting-started/), [exporters](https://opentelemetry.io/docs/languages/go/exporters/)).
     - The exporters read `OTEL_EXPORTER_OTLP_ENDPOINT` (same URL).
     - `OTEL_SDK_DISABLED` "is not currently supported by the Go SDK" (same URL). Gate the whole setup with our own `OTEL_ENABLED` (default `false`) (judgment).
     - The sampler is `ParentBased(TraceIDRatioBased(r))` in production ([sampling](https://opentelemetry.io/docs/languages/go/sampling/)).
  2. **HTTP**: `github.com/gofiber/contrib/v3/otel`. It makes one server span per request, named `{method} {route}`, and records `http.server.request.duration`. Mount it after recover ([contrib otel](https://github.com/gofiber/contrib/blob/main/v3/otel/README.md)). That histogram is the stable, recommended HTTP metric ([semconv](https://opentelemetry.io/docs/specs/semconv/http/http-metrics/)).
  3. **DB**: `pcfg.ConnConfig.Tracer = otelpgx.NewTracer()`, plus `otelpgx.RecordStats(pool)` for pool metrics ([otelpgx](https://github.com/exaring/otelpgx)). Use `WithSpanErrorFilter` to drop expected `context.Canceled` errors (same URL).
  4. **Worker**: one span per job, and the producer injects the trace context into the job payload (judgment).
  5. **Logs**: add `trace_id` to the access-log line from `trace.SpanContextFromContext(c.Context())` (judgment). Check that the contrib middleware stores the span in `c.Context()` before relying on it. Skip the `otelzap` bridge: it is v0.21.x with no v1, and the Go log bridges are "experimental" ([otelzap](https://pkg.go.dev/go.opentelemetry.io/contrib/bridges/otelzap), [instrumentation](https://opentelemetry.io/docs/languages/go/instrumentation/)).
- Traces, metrics and logs are each "Stable" in the Go SDK, but the OTLP log exporters are experimental ([otel go](https://opentelemetry.io/docs/languages/go/), [exporters](https://opentelemetry.io/docs/languages/go/exporters/)).
- **Health**: Fiber's `healthcheck` middleware serves `/livez` and `/readyz`. A probe returning `false` gives 503 ([healthcheck](https://docs.gofiber.io/middleware/healthcheck)). Readiness = `pool.Ping` plus the not-shutting-down flag.

Middleware order (judgment, consistent with the contrib README):
1. `recover`
2. `requestid`
3. `otel`
4. access log
5. `RequestContext(timeout)`
6. route groups, with auth on the API group

---

## 9. Concurrency hygiene

**Rules**
- **Handlers don't start goroutines that outlive the request.**
  - Work after the response goes through the queue adapter or an outbox row, and runs in `cmd/worker` (judgment).
  - "Make it clear when - or whether - they exit" ([CodeReviewComments#goroutine-lifetimes](https://go.dev/wiki/CodeReviewComments)). Uber: no fire-and-forget goroutines; every goroutine needs a stop signal and a way to wait for it ([uber](https://github.com/uber-go/guide/blob/master/style.md)).
- **If in-process async is unavoidable**, follow all of these:
  - Copy every value out of `fiber.Ctx` first ("valid only within the handler" [ctx](https://docs.gofiber.io/api/ctx)). Use `strings.Clone`; bound strings alias request buffers, and `Immutable` doesn't cover bound values ([bind](https://docs.gofiber.io/api/bind)).
  - Use `context.WithoutCancel(c.Context())` with its own timeout, because our request middleware cancels `c.Context()` when the handler returns.
  - Run it on a long-lived component created by Wire with `Start`/`Stop`, a `sync.WaitGroup` and a bounded semaphore. Its `Stop` runs in shutdown cleanup ([uber](https://github.com/uber-go/guide/blob/master/style.md): no goroutines in `init`, expose `Shutdown` that waits).
- **Fan-out inside a use case** uses `errgroup.WithContext` plus `SetLimit(n)`.
  - The first error cancels the derived context, and `Wait` returns that error ([errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)).
  - Don't use the derived context after `Wait` returns, because it is cancelled (same URL).
  - **Never fan out inside `WithinTx`**, since one transaction is one connection (§3.2).
- Prefer synchronous APIs; the caller adds concurrency ([CodeReviewComments#synchronous-functions](https://go.dev/wiki/CodeReviewComments)).
- Run tests with `-race` (§11). Lint with `containedctx` (context in a struct), `fatcontext` (nested contexts in loops) and `contextcheck` ([linters](https://golangci-lint.run/docs/linters/)).

---

## 10. Security

**gosec rules that matter here** ([RULES.md](https://github.com/securego/gosec/blob/master/RULES.md)):
- **SQL injection**: G201 and G202 (SQL built with format strings or concatenation), G701 (SQL injection taint).
- **Weak crypto and randomness**: G401 and G501–G507 (weak hashes and ciphers), G404 (math/rand). Tokens need crypto/rand.
- **Credentials**: G101 (hardcoded credentials), G117 (secrets serialized to JSON). The latter pairs with the `Secret` type in §7.
- **Overflow**: G115 (integer overflow in conversions, e.g. `int` to `int32` for `LIMIT` or `MaxConns`).
- **Untrusted input**:
  - G304: file path from input, relevant for the storage adapter.
  - G704: SSRF, relevant for outbound webhooks.
  - G706: log injection.
  - G124: cookie flags.
- **Not relevant to Fiber**: G112 and G114 target `net/http` servers. Fiber runs on fasthttp, so set `ReadTimeout`, `WriteTimeout` and `IdleTimeout` in `fiber.Config` yourself; the defaults are 0 ([api/fiber](https://docs.gofiber.io/api/fiber)) (judgment).
- **Suppression** is `#nosec G201 -- justification` ([gosec](https://github.com/securego/gosec)). That is a tool directive, so our no-comments rule allows it. Require the justification.

**Input size limits**
- Fiber's `BodyLimit` defaults to 4 MiB and returns 413 when exceeded. The ErrorHandler also runs for these refused requests ([api/fiber](https://docs.gofiber.io/api/fiber)).
- Set it to 1 MiB for JSON APIs. Raise it only on upload routes, or stream those to the storage adapter (judgment).
- Every DTO string and slice has `max=`.
- Reject unsupported content types with 415 ([OWASP REST](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)).
- `ReadBufferSize` (8192 by default) caps header size. Raise it only if large tokens need it ([api/fiber](https://docs.gofiber.io/api/fiber)).
- Behind a proxy, set `TrustProxy`, `TrustProxyConfig` and `ProxyHeader`. Without them `c.IP()`, and so the limiter, is unreliable ([limiter](https://docs.gofiber.io/middleware/limiter)).

**Raw SQL safety**
- Use placeholders only. The extended protocol is unaffected by the simple-protocol injection bugs ([CHANGELOG](https://github.com/jackc/pgx/blob/master/CHANGELOG.md)). Never set `QueryExecModeSimpleProtocol`.
- Dynamic `ORDER BY` uses an allowlist: a map from a DTO enum to a constant SQL fragment (judgment).
- Truly dynamic identifiers use `pgx.Identifier{...}.Sanitize()` ([pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)).
- Lists go through `= ANY($1)` (§3.4).

**Password hashing**
- Use **Argon2id with m=19456 KiB (19 MiB), t=2, p=1**, the OWASP minimum. Equivalent alternatives are m=12288/t=3 and m=9216/t=4 ([OWASP Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)).
- Use a 16-byte salt from `crypto/rand`, a 32-byte key, and store it in PHC string form (`$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>`), so parameters can be upgraded at the next login (same URL: upgrade the work factor at login).
- The `x/crypto/argon2` doc example uses RFC 9106's 2 GiB profile ([argon2](https://pkg.go.dev/golang.org/x/crypto/argon2)). Don't copy that into an API server (judgment).
- Cap password length in the DTO (e.g. `max=128`) to bound hashing cost (judgment).
- If bcrypt is ever needed, use cost ≥10 with the 72-byte limit enforced. `bcrypt.GenerateFromPassword` returns `ErrPasswordTooLong` above 72 bytes ([OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)).
- Hashing is a port (`ports.PasswordHasher`) with the implementation in `pkg/password`, so services stay testable with a fast mock (judgment).

```go
key := argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
```

**Constant-time comparison**
- `subtle.ConstantTimeCompare` returns immediately when the lengths differ, so length leaks ([subtle](https://pkg.go.dev/crypto/subtle#ConstantTimeCompare)). Only compare **fixed-length digests**, such as the re-derived Argon2 key against the stored key.
- Use `hmac.Equal` for MACs ([hmac](https://pkg.go.dev/crypto/hmac#Equal)). gosec G409 flags non-constant-time HMAC comparison ([RULES.md](https://github.com/securego/gosec/blob/master/RULES.md)).
- API keys and reset tokens: store `sha256(token)` and look up by the hash. The secret is never compared byte-wise in Go and never stored in plain text (judgment).

**Process**
- Run `govulncheck` in CI, along with `go vet` and tests with `-race`. Fuzz parsers ([go security best practices](https://go.dev/doc/security/best-practices)).
- Return generic 5xx bodies. Use 401 for missing or invalid credentials and 403 for an authenticated user lacking a role ([OWASP REST](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)). Use 404 for rows the user doesn't own (§4).

---

## 11. Testing strategy per layer

| Layer | Where | How | What it proves |
|---|---|---|---|
| Entities | `test/unit/core/entities` | Pure specs with `DescribeTable` | Every invariant and state transition, including each sentinel |
| Services | `test/unit/core/services` | matryer mocks from `test/mocks`. The Transactor mock is `WithinTxFunc: func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }` | Orchestration, authorization decisions, the `ActorID` passed to owner-scoped ports, error propagation |
| HTTP | `test/unit/adapters/http` | `app.Test(req)` with mocked services. The default `TestConfig` has a 1s timeout ([api/app](https://docs.gofiber.io/api/app)) | Binding, DTO validation → 422, auth middleware → 401/403, every sentinel → status and problem+json shape, 413 over the body limit, request ID header. **No business logic.** |
| Repositories | `test/integration/adapters/database` | Real Postgres (testcontainers) with goose migrations applied | SQL correctness, constraint → sentinel mapping, owner scoping (two users), keyset paging edges, `WithinTx` rollback |
| End-to-end | `test/integration/api` | Real Wire graph against the container | One happy path per endpoint, plus the IDOR spec |

**Ginkgo/Gomega patterns**
- "Declare in container nodes, initialize in setup nodes" ([ginkgo](https://onsi.github.io/ginkgo/)). Never assign shared variables in a `Describe` body.
- `Entry` parameters are evaluated when the tree is built, so they can't read values set in `BeforeEach`. Pass constructors, or use `DescribeTableSubtree` (same URL).
- Name each entry after the behaviour (`"rejects banned users"`), not the inputs.
- `MatchError(sentinel)` checks `errors.Is` first ([gomega](https://onsi.github.io/gomega/)). Use it for every error assertion.
- Use `BeComparableTo(x, cmpopts...)` for whole-struct diffs (same URL).
- `Eventually(..., ctx)` polls until the context is cancelled unless a timeout is given (same URL). Always pass a timeout.
- Use `SpecContext` with `SpecTimeout` on integration specs ([ginkgo](https://onsi.github.io/ginkgo/)).

```go
DescribeTable("activating a user",
	func(from entities.UserStatus, match types.GomegaMatcher) {
		_, err := entities.User{Status: from}.Activate()
		Expect(err).To(match)
	},
	Entry("activates a pending user", entities.UserStatusPending, BeNil()),
	Entry("rejects an active user", entities.UserStatusActive, MatchError(entities.ErrUserAlreadyActive)),
	Entry("rejects a banned user", entities.UserStatusBanned, MatchError(entities.ErrUserBanned)),
)
```

**Integration database**
- testcontainers `postgres.Run(ctx, "postgres:18", ...)`. **The wait strategy must be set explicitly**:
  ```go
  wait.ForLog("database system is ready to accept connections").WithOccurrence(2)
  ```
  ([testcontainers postgres](https://golang.testcontainers.org/modules/postgres/)).
- Start serial (judgment):
  - `BeforeSuite` starts the container and runs goose.
  - `AfterEach` runs `TRUNCATE <app tables> RESTART IDENTITY CASCADE`, which is simple and keeps the pool valid.
  - `Snapshot` and `Restore` also exist; `Restore` recreates the database, and you must never use `postgres` as the DB name (same URL).
- Go parallel when the suite gets slow (judgment):
  - `SynchronizedBeforeSuite` process 1 starts the container and migrates a template DB.
  - Every process creates `test_<GinkgoParallelProcess()>` from that template ([ginkgo](https://onsi.github.io/ginkgo/)).
- Label integration suites with `RunSpecs(t, "...", Label("integration"))` (same URL).

**CI commands** (flags from [ginkgo](https://onsi.github.io/ginkgo/))

```sh
ginkgo -r -p --randomize-all --randomize-suites --race --fail-on-pending --fail-on-empty --keep-going \
  --label-filter='!integration' --cover --coverpkg=./internal/... --coverprofile=unit.out ./test/unit
ginkgo -r --race --label-filter='integration' --coverpkg=./internal/... --coverprofile=integration.out ./test/integration
```

- **`--coverpkg` is mandatory with our layout.** Specs live in `test/...`, and by default coverage counts only "the code in the suite's package" ([ginkgo](https://onsi.github.io/ginkgo/)).
- The race detector costs 2–20× time and 5–10× memory, and finds only races on executed paths ([race detector](https://go.dev/doc/articles/race_detector)). Run it on every CI run anyway.
- Coverage expectations (judgment): no global gate. `internal/core/...` ≥ 80% of statements from unit specs, and adapters covered by integration specs. Review uncovered branches; don't chase a number.

**mockery v3**
- Set `template: matryer` explicitly (the default is `testify`). Per-package `config` takes `all: true`, `dir`, `pkgname`, and `packages` keys are import paths ([mockery config](https://vektra.github.io/mockery/latest/configuration/), [matryer](https://vektra.github.io/mockery/latest/template/matryer/)).
- Matryer mocks expose `XFunc` fields and `XCalls()` (same URL).

```yaml
template: matryer
packages:
  github.com/ORG/PROJECT/internal/core/ports:
    config:
      all: true
      dir: test/mocks/core/ports
      pkgname: mocks
```

**Conflict (fixed tools, mitigate only).**
- The Go wiki says "Avoid the use of 'assert' libraries" ([TestComments](https://go.dev/wiki/TestComments)).
- Gomega is one, and it is fixed. Mitigation: use matchers that print diffs (`BeComparableTo`) and keep one behaviour per `It`.

---

## 12. Lint configuration notes (golangci-lint v2)

- Use `version: "2"`, `linters.default: standard`, `formatters.enable: [gofumpt, goimports]` and `formatters.settings.goimports.local-prefixes: [github.com/ORG/PROJECT]` ([config](https://golangci-lint.run/docs/configuration/file/), [formatters](https://golangci-lint.run/docs/formatters/configuration/)).
- **Enable, each with a reason** ([linters](https://golangci-lint.run/docs/linters/)):
  - `errorlint`: the Go 1.13 wrapping scheme.
  - `errname`: the `Err`/`Error` naming rule.
  - `nilerr` and `nilnil`.
  - `contextcheck` and `noctx`.
  - `containedctx` and `fatcontext`.
  - `sqlclosecheck`, which covers `pgx.Query`.
  - `rowserrcheck`.
  - `gosec`.
  - `ginkgolinter`.
  - `exhaustive`, for entity status enums.
  - `forcetypeassert`.
  - `spancheck`, if OTel is on.
  - `nolintlint`.
  - `unparam`.
- **Disable `wrapcheck`** (judgment). It requires wrapping errors from external packages ([linters](https://golangci-lint.run/docs/linters/)), which contradicts "handlers return errors unchanged."
- **Disable comment-requiring rules** to fit our no-comments convention (judgment): revive's `exported` rule, and `godot`.
- **Architecture guard** with `depguard` (judgment; not fetched, so verify the v2 syntax):
  - `internal/core/**` may not import `internal/adapters`, `gofiber`, `jackc/pgx` or `go.uber.org/zap`.
  - `internal/adapters/http` may not import `jackc/pgx`.
  - Repository files may not call `pool.Query` directly (or enforce this in review).
  - ThreeDots enforces the same dependency rule with `go-cleanarch` ([clean-architecture](https://threedots.tech/post/introducing-clean-architecture/)).

---

## Decisions to confirm

Each item has my recommended default **in bold**.

1. **Context-carried transactions.**
   - ThreeDotsLabs rejects them, and ardanlabs injects the tx explicitly. We keep them because they are fixed.
   - **Keep `WithinTx`; nested calls join the outer tx; add the §3.2 guardrails (`Conn` is the only accessor, a rollback spec per repository, depguard).**
2. **Who owns authorization.** **Service plus SQL owner scoping. Middleware does authentication and coarse role gates only.**
3. **Another user's row.** OWASP allows hiding existence; evrone returns 403. **Return 404 (`ErrXNotFound`) everywhere.**
4. **Errors that carry a field.** The alternative is a typed `ConflictError{Field}` for every conflict. **Use a sentinel per conflict and a mapper table that adds the field. Use a typed `entities.ValidationError` only for multi-field domain validation.**
5. **Request deadline.** The alternative is Fiber's `timeout` middleware. **Use our own `RequestContext` middleware (no goroutine). Defaults: 10s request, 15s shutdown, 20s compose `stop_grace_period`.**
6. **Server-side timeouts.** **`statement_timeout` = 30s and `idle_in_transaction_session_timeout` = 60s, set through `RuntimeParams`.**
7. **ID generation and cursor.** **Generate IDs in the app with `uuid.NewV7()`. Use an id-only cursor for creation order, `(col, id)` for other sorts, two SQL constants, `limit+1`, and no total count.**
8. **PostgreSQL major for compose and testcontainers.** The other option is 19, which is current. **Use 18.** It has `uuidv7()` and NOT NULL `NOT VALID`, and pgx added PG19 support only in Dec 2026.
9. **Migrations.** **Run them as a separate one-shot step, never on API startup. Every transactional migration that alters an existing table starts with `SET LOCAL lock_timeout`.**
10. **Password hashing.** **Argon2id m=19 MiB, t=2, p=1, PHC string, behind `ports.PasswordHasher`.** Choose bcrypt only if FIPS or ops constraints demand it.
11. **Observability.** **Include the OTel traces and HTTP/DB metrics code, gated by `OTEL_ENABLED=false` by default. No zap→OTel bridge; add `trace_id` to the access log.**
12. **Logging inside services.** **None. Errors are returned, and the mapper or job runner logs once. Add a logger port only when a use case degrades gracefully.**
13. **Async work from handlers.** **Always go through the worker (queue or outbox). In-process goroutines only through a Wire-managed component with Start and Stop.**
14. **Integration test isolation.** **Serial suite with TRUNCATE between specs. Move to template DB per Ginkgo process once the suite is slow.**
15. **Coverage.** **No global gate. 80% statements on `internal/core/...`, measured with `--coverpkg=./internal/...`.**
16. **Linters.** **Disable `wrapcheck` and comment-requiring rules. Add the §12 set plus depguard boundaries.**
17. **`pgxpool.New2`.** **Stay on `NewWithConfig` until `New2` has semver guarantees.**
18. **Request ID trust.** Fiber reuses an incoming valid `X-Request-ID`. The alternative is to always generate one. **Accept it for correlation only. Never use it for authorization or as an idempotency key.**
19. **Entity construction.** ThreeDots uses private fields. **Keep exported value types. New aggregates are built only with `entities.NewX(...) (X, error)` and changed only through transition methods. Review flags struct literals outside repositories and tests.**
