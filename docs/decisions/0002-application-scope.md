# 0002. Application scope

Status: accepted, 2026-12-27; order of work changed, 2026-12-31: the web app comes after the todo API, before authentication; the web app built from briefs, 2027-01-01; renumbered, 2027-01-02.

## Decision

- The reference application is a todo app, kept as small as the patterns allow:
  - todos belong to users; there are no lists;
  - simple authentication: register, login, logout, `me`, a session cookie, and ownership checks;
  - email verification after registration, with a mailer and Mailpit, as the last backend step;
  - a queue and a worker are revisited later; no file storage.
- The backend is built in slices, each with its own spec and plan:
  1. `POST /api/v1/todos` with the whole foundation (done);
  2. the rest of the todo API: list with pagination, get, update, delete (done; its contract is in http-api.md);
  3. authentication and ownership;
  4. email verification.
- The order of work: slices 1 and 2, then the web app (Next.js) on that API, then slices 3 and 4.
- The web foundation (web.md) and the todos screen (web-data.md) were built directly from owner-approved briefs, without a spec and a plan: "build it directly, we fix it on the running screen" (owner, 2027-01-01).
- The impeccable design pass and an SEO reviewer agent come with the public pages. SEO is proven on public static pages (landing, sitemap, robots, canonical, `noindex` on the app's own pages), not on user data.

## Why

Each slice should exercise patterns every real project needs (layers, pagination, ownership, mail) without logic that only a todo app needs.

The owner wanted the todo CRUD done before the web app starts, so the web app has a real API to build on; authentication and email verification follow the web app (owner, 2026-12-30).

## Where it lives

- `docs/superpowers/specs/` (one design per slice).
