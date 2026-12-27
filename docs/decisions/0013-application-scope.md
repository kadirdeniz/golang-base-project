# 0013. Application scope

Status: accepted, 2026-12-27.

## Decision

- The reference application is a todo app, kept as small as the patterns allow:
  - todos belong to users; there are no lists;
  - simple authentication: register, login, logout, `me`, a session cookie, and ownership checks;
  - email verification after registration, with a mailer and Mailpit, as the last backend step;
  - a queue and a worker are revisited later; no file storage.
- The backend is built in slices, each with its own spec and plan:
  1. `POST /api/v1/todos` with the whole foundation (done);
  2. the rest of the todo API: list with pagination, get, update, delete;
  3. authentication and ownership;
  4. email verification.
- The frontend (Next.js) comes after the backend, with design through the impeccable skill and an SEO reviewer agent. SEO is proven on public static pages (landing, sitemap, robots, canonical, `noindex` on the app's own pages), not on user data.

## Why

Each slice should exercise patterns every real project needs (layers, pagination, ownership, mail) without logic that only a todo app needs.

## Where it lives

- `docs/superpowers/specs/` (one design per slice).
