# 0021. Web data access

Status: accepted, 2027-01-01; after the branch review, 2027-01-02: the list state kept on a locale switch, body-less error answers, modified clicks on page links, an emptied page, and the simpler 422 mapping; the form test moved from `vi.mock` to MSW, 2027-01-02.

How the web app (0020) reaches the Go API, types its answers, reads and writes data, and turns API errors into form errors and toasts. The todos screen is the example of every piece.

## Decision

### From the browser to the API

- The browser calls only the web app's own origin, under `/api/v1/...`. `next.config.ts` has one `rewrites` rule that forwards `/api/v1/:path*` to `${API_ORIGIN}/api/v1/:path*`.
- `API_ORIGIN` is the Go API's origin. It defaults to `http://localhost:8080`, the API's default port in `.env.development`; `make web-dev` sets it to `http://localhost:$API_PORT`, the checkout's own API (0015).
- `next build` writes the rewrite's destination into `.next/routes-manifest.json`, so `API_ORIGIN` is read when the app is built, not when it starts. The web production image (its own slice, 0014, 0015) passes it at build time.
- There are no Next.js API routes and no business logic in Next.js. The Go API has no CORS: it only ever sees requests the web server forwards.

### Types

- `openapi-typescript` generates `web/src/types/api.ts` from `api/swagger.json`: `pnpm --dir web generate`, which `make generate` runs after swag. The file is committed, never edited, and left out of Prettier (0017).
- Every member of a response DTO is marked required in the OpenAPI, so the generated types have no optional members where the API always writes one. 0019 says a response contains every member, a member without a value as `null`. The tag is `binding:"required"` (`todo.Response`, `todo.ListResponse`). `problem.Details` is not a resource; its `errors` is left out when empty, so it stays optional.

### HTTP

- `web/src/lib/api-client.ts` holds the one typed client, `api = createClient<paths>({ baseUrl: "/api/v1" })` from `openapi-fetch`, and `ApiError`, which carries the HTTP status and, when the answer has one, the problem+json body (0009).
- Each operation calls the client and throws for a non-2xx answer: `const { data, error, response } = await api.GET(...)`, then `if (error || !response.ok) throw new ApiError(response.status, error)`, then `return data`. `openapi-fetch` answers a non-2xx response without a body with `error: undefined`, so `response.ok` is checked too; checking `error` keeps `data` narrowed to the success type.

### Reading and writing

- TanStack Query for every read (`useQuery`) and write (`useMutation`). `components/query-provider.tsx` creates one `QueryClient` per browser tab, with the library's default options. The root layout, `[locale]/layout.tsx`, renders it inside `NextIntlClientProvider` and the theme provider, with the `Toaster` beside it. A locale switch remounts that layout, so it starts with a new, empty cache and fetches again.
- One file per operation in `features/<feature>/api/`, as Bulletproof React does: `get-todos.ts` (`getTodosQueryOptions`, `useTodos`, the `TodosQuery` type), `create-todo.ts` (`createTodoInputSchema`, `useCreateTodo`), `update-todo.ts` (`useUpdateTodo`), `delete-todo.ts` (`useDeleteTodo`).
- A list's query key is `[<resource>, query]` (`["todos", { page, limit, sort, order, completed }]`). Writes wait for the server and then invalidate `[<resource>]`: a create or delete on success, an update on settle. The hook returns the invalidation's promise, so the mutation stays pending until the list has been fetched again.
- Completing a todo is optimistic in the UI only: while the update is pending, the checkbox shows the value sent (`toggle.variables.completed`). Nothing is written into the cache. An error rolls it back by itself, and the invalidation on settle brings the server's value.
- `useTodos` keeps the previous page on screen while the next one loads (`placeholderData: keepPreviousData`), and the list is dimmed and `aria-busy` meanwhile.

### Forms and errors

- react-hook-form with zod through `zodResolver` (`@hookform/resolvers`), rendered with shadcn's `field` components and `Controller`. Forms set `noValidate`, so zod validates in the app's language.
- An operation's input schema lives in its `api/` file and mirrors the API's DTO rules (0010). A title is required, not blank, and at most 200 characters. Characters are counted as code points (`[...title].length`), as Go's validator counts runes, so an emoji counts once. Editing a title reuses `createTodoInputSchema`, because a PATCH member follows its create rules.
- A schema's messages are the API's error codes (`required`, `too_long`, `invalid`). A client error and a server error then render through the same ICU `select` message (`todos.titleError`), and an unknown code falls to its `other` branch.
- `setFieldErrors(error, form.setError)` in `lib/api-client.ts` writes a `/problems/validation-error` answer to the form: each body pointer becomes a field by dropping its `#/` (`#/title` → `title`), with its code as the message. It answers whether it wrote any field. A form with nested members maps their pointers when one exists.
- Every other write error is a toast (`sonner`, shadcn's `Toaster` in the root layout), with a message that names the failure and the recovery. A failed read shows an error state with a retry button.

### List state in the URL

- A list's state is its URL's search params: `page`, `sort`, `order`, `completed` (`?page=2&sort=title`). `features/todos/utils/todos-query.ts` turns them into the API query (`toTodosQuery`). An absent or invalid value falls back to the API's default, the order defaults per sort as the API's does, and `limit` is fixed at 20 and never in the URL.
- A change is written with `window.history.pushState`, which Next.js syncs with `useSearchParams` without a server round trip; Back undoes it. Changing the filter, the sort or the order drops `page`; changing the sort also drops `order`.
- Page links are shadcn `pagination` links with `href="?page=n"`. A plain click pushes the same way and scrolls to the top; a Cmd, Ctrl or Shift click is left to the browser, which opens the link in a new tab or window. A page past the last shows an empty state with the pagination.
- Deleting the only todo on a page after the first replaces the URL with the previous page (`replaceState`, so Back skips the emptied page).
- Switching locale keeps the search params: `LocaleSwitcher` replaces `${pathname}${window.location.search}`, and next-intl adds the locale prefix.
- Dates are formatted by next-intl's `useFormatter` in the browser's time zone, passed explicitly. The list renders only in the browser, and next-intl's configured zone would be the server's, which for a prerendered page is the build machine's.

### Tests

- Vitest next to the code (0020): `lib/api-client.test.ts` (the 422 function), `features/todos/utils/todos-query.test.ts` (defaults, fallbacks, the order per sort), `components/locale-switcher.test.tsx` (the search params kept on a locale switch), and `features/todos/components/create-todo-form.test.tsx`. The form test renders the real form, hook, schema and client through `renderWithProviders`, and declares the API's answers with MSW handlers (0016): it checks the client validation message, the request body the form sends, the field error of a 422 and the toast of another error. No module of ours is `vi.mock`ed.
- The todos screen is tested through the page: `app/[locale]/todos/page.test.tsx` renders `TodosPage`, which renders in jsdom, so the test covers the composition of the form, the toolbar and the list as the user gets it. One test per flow, with handlers typed from the OpenAPI through openapi-msw.
- The Playwright e2e comes with its own slice (0015, 0016).

## Why

- The owner approved this on 2027-01-01. The web origin forwards to the API, so the browser sees one origin: no CORS, and later no cross-site cookies for auth. The libraries are used directly, with no layer of their own.
- The types are generated from the OpenAPI the Go API already publishes, so a change to a DTO shows up as a type error in the web app after `make generate`.
- `binding:"required"` rather than `validate:"required"`: swag v2 rc6 reads both tags for `required` (`IsRequired` in `field_parserv3.go`). Nothing in the application reads `binding`: Fiber validates with `validate` through the app's validator. So the tag cannot change validation, and it does not claim a rule a response never runs (`validate:"required"` would reject a `false` `completed`).
- `openapi-fetch` answers `{ data, error, response }` instead of throwing. Checking `error` at each call narrows `data` to the success type. A middleware that throws would not narrow it, so every caller would have to assert it.
- Optimistic completion through the mutation's variables: TanStack Query's guide describes it as the simpler form when one place shows the pending value, and it needs no cache writes and no rollback code.
- `pushState` for the list state: the list is fetched in the browser, so a server round trip per filter change would only add latency. Next.js documents `pushState` for search params such as a sort.

## Where it lives

- `web/next.config.ts` (the rewrite), `Makefile` (`generate`, which depends on `web-install` because `openapi-typescript` runs from `web/node_modules`; `web-dev`), `web/package.json` (`generate`).
- `web/src/types/api.ts` (generated), `web/src/lib/api-client.ts`, `web/src/components/query-provider.tsx`, `web/src/components/locale-switcher.tsx`, `web/src/app/[locale]/layout.tsx`.
- `web/src/features/todos/`: `api/` (one file per operation), `components/` (`create-todo-form.tsx`, `todos-toolbar.tsx`, `todos-list.tsx`, `todo-item.tsx`, `update-todo-form.tsx`, `delete-todo.tsx`, `todos-pagination.tsx`), `utils/todos-query.ts`; the route `web/src/app/[locale]/todos/page.tsx` (`noindex`).
- `internal/adapters/http/todo/dto.go` (`binding:"required"`), `api/`.
- shadcn components added for the screen: `pnpm dlx shadcn@latest add alert-dialog pagination sonner checkbox input field skeleton tabs select empty` (`label` and `separator` come with `field`).
