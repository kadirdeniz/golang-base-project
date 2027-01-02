---
paths:
  - "web/**"
---

## From the browser to the API

- Call only the web app's own origin, under `/api/v1/...`. `next.config.ts` has one `rewrites` rule that forwards `/api/v1/:path*` to `${API_ORIGIN}/api/v1/:path*`.
- Set `API_ORIGIN` to the Go API's origin. It defaults to `http://localhost:8080`, the API's default port in `.env.development`. `make web-dev` sets it to `http://localhost:$API_PORT`, the checkout's own API.
- Pass `API_ORIGIN` at build time in the web production image: `next build` writes the rewrite's destination into `.next/routes-manifest.json`, so it is read when the app is built, not when it starts.
- Write no Next.js API routes and no business logic in Next.js. The Go API has no CORS: it only sees requests the web server forwards.

## Types

- Generate `web/src/types/api.ts` from `api/swagger.json` with `openapi-typescript` (`pnpm --dir web generate`, which `make generate` runs after swag). Commit it, never edit it, and keep it out of Prettier.
- Mark every member of a response DTO required in the OpenAPI (`binding:"required"` on `todo.Response` and `todo.ListResponse`; see http-api.md), so the generated types have no optional member where the API always writes one. `problem.Details` is not a resource: its `errors` is left out when empty, so it stays optional.

## HTTP

- Keep the one typed client in `web/src/lib/api-client.ts`: `api = createClient<paths>({ baseUrl: "/api/v1" })` from `openapi-fetch`, and `ApiError`, which carries the HTTP status and, when the answer has one, the problem+json body.
- Make each operation call the client and throw for a non-2xx answer:
  - `const { data, error, response } = await api.GET(...)`;
  - `if (error || !response.ok) throw new ApiError(response.status, error)`;
  - `return data`.
- Check `response.ok` as well as `error`: `openapi-fetch` answers a non-2xx response without a body with `error: undefined`. Checking `error` keeps `data` narrowed to the success type.

## Reading and writing

- Use TanStack Query for every read (`useQuery`) and write (`useMutation`).
- Create one `QueryClient` per browser tab in `components/query-provider.tsx`, with the library's default options. The root layout, `[locale]/layout.tsx`, renders it inside `NextIntlClientProvider` and the theme provider, with the `Toaster` beside it. A locale switch remounts that layout, so it starts with an empty cache and fetches again.
- Write one file per operation in `features/<feature>/api/`: `get-todos.ts` (`getTodosQueryOptions`, `useTodos`, the `TodosQuery` type), `create-todo.ts` (`createTodoInputSchema`, `useCreateTodo`), `update-todo.ts` (`useUpdateTodo`), `delete-todo.ts` (`useDeleteTodo`).
- Key a list's query `[<resource>, query]` (`["todos", { page, limit, sort, order, completed }]`).
- Make writes wait for the server, then invalidate `[<resource>]`: a create or delete on success, an update on settle. Return the invalidation's promise, so the mutation stays pending until the list has been fetched again.
- Make completing a todo optimistic in the UI only: while the update is pending, the checkbox shows the value sent (`toggle.variables.completed`). Write nothing into the cache. An error rolls it back by itself, and the invalidation on settle brings the server's value.
- Keep the previous page on screen while the next one loads (`placeholderData: keepPreviousData` in `useTodos`), and dim the list and set `aria-busy` meanwhile.

## Forms and errors

- Use react-hook-form with zod through `zodResolver` (`@hookform/resolvers`), rendered with shadcn's `field` components and `Controller`. Set `noValidate` on forms, so zod validates in the app's language.
- Keep an operation's input schema in its `api/` file, mirroring the API's DTO rules (see http-api.md). A title is required, not blank, and at most 200 characters.
  - Count characters as code points (`[...title].length`), as Go's validator counts runes, so an emoji counts once.
  - Editing a title reuses `createTodoInputSchema`, because a PATCH member follows its create rules.
- Make a schema's messages the API's error codes (`required`, `too_long`, `invalid`). A client error and a server error then render through the same ICU `select` message (`todos.titleError`), and an unknown code falls to its `other` branch.
- Write a `/problems/validation-error` answer to the form with `setFieldErrors(error, form.setError)` in `lib/api-client.ts`: each body pointer becomes a field by dropping its `#/` (`#/title` → `title`), with its code as the message. It answers whether it wrote any field. A form with nested members maps their pointers when one exists.
- Show every other write error as a toast (`sonner`, shadcn's `Toaster` in the root layout), with a message that names the failure and the recovery. Show a failed read as an error state with a retry button.

## List state in the URL

- Keep a list's state in its URL's search params: `page`, `sort`, `order`, `completed` (`?page=2&sort=title`). `features/todos/utils/todos-query.ts` turns them into the API query (`toTodosQuery`).
  - An absent or invalid value falls back to the API's default, and the order defaults per sort as the API's does.
  - `limit` is fixed at 20 and never in the URL.
- Write a change with `window.history.pushState`, which Next.js syncs with `useSearchParams` without a server round trip; Back undoes it.
  - Changing the filter, the sort or the order drops `page`; changing the sort also drops `order`.
- Make page links shadcn `pagination` links with `href="?page=n"`. A plain click pushes the same way and scrolls to the top. Leave a Cmd, Ctrl or Shift click to the browser, which opens the link in a new tab or window.
- Show an empty state with the pagination for a page past the last.
- When deleting the only todo on a page after the first, replace the URL with the previous page (`replaceState`, so Back skips the emptied page).
- Keep the search params on a locale switch: `LocaleSwitcher` replaces `${pathname}${window.location.search}`, and next-intl adds the locale prefix.
- Format dates with next-intl's `useFormatter` in the browser's time zone, passed explicitly. The list renders only in the browser, and next-intl's configured zone would be the server's, which for a prerendered page is the build machine's.

## Web tests of this layer

- Test `lib/api-client.ts` (the 422 function), `features/todos/utils/todos-query.ts` (defaults, fallbacks, the order per sort) and `components/locale-switcher.tsx` (the search params kept on a locale switch) next to the code.
- Test `create-todo-form.tsx` by rendering the real form, hook, schema and client through `renderWithProviders`, with the API's answers as MSW handlers. Check the client validation message, the request body the form sends, the field error of a 422 and the toast of another error.
- Test the todos screen through the page: `app/[locale]/todos/page.test.tsx` renders `TodosPage`, so the test covers the composition of the form, the toolbar and the list as the user gets it. Write one test per flow, with handlers typed from the OpenAPI through openapi-msw.
- See tests.md for the web test rules.

## Why

- The web origin forwards to the API, so the browser sees one origin: no CORS, and later no cross-site cookies for auth. The libraries are used directly, with no layer of their own.
- The types come from the OpenAPI the Go API already publishes, so a change to a DTO shows up as a type error in the web app after `make generate`.
- `binding:"required"` rather than `validate:"required"`: swag v2 rc6 reads both tags for `required` (`IsRequired` in `field_parserv3.go`). Nothing in the application reads `binding`: Fiber validates with `validate` through the app's validator. So the tag cannot change validation, and it does not claim a rule a response never runs (`validate:"required"` would reject a `false` `completed`).
- `openapi-fetch` answers `{ data, error, response }` instead of throwing. Checking `error` at each call narrows `data` to the success type; a middleware that throws would not, and every caller would have to assert it.
- Optimistic completion through the mutation's variables is TanStack Query's simpler form when one place shows the pending value: no cache writes and no rollback code.
- `pushState` for the list state: the list is fetched in the browser, so a server round trip per filter change would only add latency. Next.js documents `pushState` for search params such as a sort.

## Where it lives

- `web/next.config.ts` (the rewrite), `web/package.json` (`generate`), `Makefile` (`generate`, which depends on `web-install` because `openapi-typescript` runs from `web/node_modules`; `web-dev`).
- `web/src/types/api.ts` (generated), `web/src/lib/api-client.ts`, `web/src/components/query-provider.tsx`, `web/src/components/locale-switcher.tsx`, `web/src/app/[locale]/layout.tsx`.
- `web/src/features/todos/`: `api/`, `components/` (`create-todo-form.tsx`, `todos-toolbar.tsx`, `todos-list.tsx`, `todo-item.tsx`, `update-todo-form.tsx`, `delete-todo.tsx`, `todos-pagination.tsx`), `utils/todos-query.ts`; the route `web/src/app/[locale]/todos/page.tsx` (`noindex`).
- `internal/adapters/http/todo/dto.go` (`binding:"required"`), `api/`.
- shadcn components the todos screen adds: `pnpm dlx shadcn@latest add alert-dialog pagination sonner checkbox input field skeleton tabs select empty` (`label` and `separator` come with `field`).
