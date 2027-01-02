---
paths:
  - "web/**"
---

## Stack

- Use Next.js 16.5.3 (App Router, Turbopack), React 19.3, TypeScript with `strict`, pnpm 12.16.1 (`packageManager`) and Node 26 (`engines.node: 26.x`).
- Keep Cache Components and Partial Prefetching on (`cacheComponents`, `partialPrefetching` in `next.config.ts`), as create-next-app 16.5 generates them.
- Use Tailwind CSS v4 through `@tailwindcss/turbopack`, as create-next-app generates it (no PostCSS configuration).
- Use shadcn CLI 4.24 with `components.json` style `base-nova` (primitives from `@base-ui/react`), `lucide-react` icons, RTL off.
- Use next-intl 4.17 for internationalisation and next-themes 0.4.6 for the theme.
- Use ESLint 10 flat configuration (`eslint-config-next` core-web-vitals and typescript, `eslint-plugin-check-file`), Prettier 3 with `prettier-plugin-tailwindcss` (`semi: false`, the style shadcn generates), and Vitest 5 with jsdom and Testing Library (`react`, `dom`, `user-event`).
- Add a dependency at its latest release with pnpm's default caret range. Commit `pnpm-lock.yaml` and install with `--frozen-lockfile`.
- List every dependency build script in `pnpm-workspace.yaml`'s `allowBuilds` as `false`: pnpm 12 stops on one that is not listed, and the prebuilt binaries are used.
- Write no comments in code or configuration, except what a tool needs.
- Use no Next.js API routes and no business logic in Next.js. Data access is in web-data.md.

## Setup commands

- Create the app with the official CLIs, then trim create-next-app's demo page, SVGs and README:
  - `pnpm create next-app@16.5.3 web --ts --tailwind --eslint --app --src-dir --import-alias "@/*" --use-pnpm --disable-git --no-react-compiler --no-agents-md --no-agent-feedback --yes`
  - in `web/`: `pnpm dlx shadcn@latest init --base base --preset nova --no-rtl --no-monorepo`
  - then `pnpm dlx shadcn@latest add button dropdown-menu`; the todos screen's components are listed in web-data.md.
- Add shadcn components only with `pnpm dlx shadcn@latest add <name>`. Never edit them by hand.

## Structure

Bulletproof React, adapted to the App Router:

```
web/
  messages/{en,tr}.json     one message file per locale
  src/
    app/[locale]/           routes only: layouts and pages compose features and shared components
    app/globals.css         Tailwind, the shadcn tokens and the palette
    components/ui/          shadcn components, generated
    components/layouts/     shared layout pieces (header.tsx)
    components/             other shared components (theme-toggle.tsx, locale-switcher.tsx, theme-provider.tsx, query-provider.tsx)
    config/                 environment and app constants
    features/<feature>/     one folder per feature, with api/, components/, hooks/, types/, utils/ as needed
    hooks/, types/, utils/  shared code
    lib/                    preconfigured libraries: lib/i18n/ (next-intl), lib/api-client.ts
    testing/                test setup and helpers (see tests.md)
    proxy.ts                the next-intl locale middleware (Next 16's proxy)
```

- Create a folder with its first file: `config/`, `hooks/` and `utils/` do not exist until something needs them.
- Put no business logic in `app/`.
- Import `cn` from the `cn` package everywhere, as shadcn 4.24 generates it. Do not keep `lib/utils.ts` (the re-export `shadcn init` writes): nothing imports it, and `shadcn add` works without it.
- Keep `proxy.ts` in `src/`, beside `app/`: with a `src/` directory, Next reads the proxy only from there.
- Import `src/` files with `@/` (tsconfig `paths`; Vitest reads them with `resolve.tsconfigPaths`).
- Keep the import direction, enforced by ESLint's `import/no-restricted-paths`: shared code (`components`, `config`, `hooks`, `lib`, `types`, `utils`) → `features` → `app`.
  - A feature never imports another feature (one zone per folder under `src/features`, read from the file system, so a new feature needs no configuration change).
  - `features` never imports `app`; shared code never imports `features` or `app`.
  - `testing` is not restricted.
- Name files and folders under `src/` in kebab-case, enforced by `eslint-plugin-check-file`. Under `src/app/` Next's folder conventions (`[locale]`, `(group)`) are allowed, and middle extensions (`.test`) are ignored.

## Internationalisation

- Use next-intl with i18n routing. Locales are `en` (the default) and `tr`, always in the URL (`/en`, `/tr`). A path without a locale redirects to the default one (`/` → `/en`, `/todos` → `/en/todos`).
- Keep detection from `Accept-Language` and the `NEXT_LOCALE` cookie off (`localeDetection: false`). The URL alone decides the language.
- `src/lib/i18n/` holds `routing.ts` (`defineRouting`), `navigation.ts` (`createNavigation`: the locale-aware `Link`, `redirect`, `usePathname`, `useRouter`, `getPathname`) and `request.ts` (`getRequestConfig`: the locale from `next/root-params`, a 404 for an unknown one, the messages from `messages/<locale>.json`). `next.config.ts` wires `request.ts` with `createNextIntlPlugin`.
- Make the root layout `src/app/[locale]/layout.tsx`: `generateStaticParams` over the locales (Cache Components requires it, and both locales are prerendered), `<html lang>` from the locale, the title and description per locale from the messages, and `NextIntlClientProvider`.
- Put all UI copy in the messages. Namespaces are camelCase (`app`, `home`, `themeToggle`, `localeSwitcher`). Write a language's name in that language (`localeSwitcher.locale`, an ICU `select`).
- Keep `en.json` and `tr.json` on the same keys. `messages/messages.test.ts` checks it.
- Use the locale-aware `Link` and router calls from `@/lib/i18n/navigation` inside the app.

## Theme

- Use next-themes' `ThemeProvider` in the root layout with `attribute="class"`, `defaultTheme="system"`, `enableSystem` and `disableTransitionOnChange`. Set `<html suppressHydrationWarning>`: the provider's inline script sets the class before the first paint, and the server did not render it.
- Use the provider through `components/theme-provider.tsx`, which passes `scriptProps={{ type: "text/plain" }}` in the browser only.
- Offer light, dark and system in `ThemeToggle`, and English and Türkçe in `LocaleSwitcher`, which replaces the locale on the current path. Both sit in the header (`components/layouts/header.tsx`).

## Palette

- Use one colour: deep teal, OKLCH hue 185. Define every shadcn token, from `--background` to `--sidebar-ring` with `--chart-1` to `--chart-5`, in OKLCH for `:root` and `.dark` in `src/app/globals.css`.
- Use token names in components (`bg-primary`, `text-muted-foreground`), never raw colours.
- Give neutrals a chroma of 0.002 to 0.02 at hue 185. Make the charts a lightness ramp of the same hue.
- Keep these values:
  - primary `oklch(0.43 0.075 185)` in light and `oklch(0.74 0.11 185)` in dark (0.075 is the largest chroma sRGB holds at that lightness);
  - destructive `oklch(0.48 0.19 27.3)` in light and `oklch(0.82 0.1 22.2)` in dark;
  - `--input`, the border of every form control, `oklch(0.64 0.015 185)` in light and `oklch(0.52 0.02 185)` in dark.
- Make every token meet WCAG AA in both themes: 4.5:1 for text and 3:1 for a control's border (WCAG 1.4.11), in every state a generated component draws, hover included. A token that fails moves; never edit the generated component.
- Measured contrast, light / dark:
  - body text 17.3 / 17.0; muted text at least 5.7 / 6.3 on every surface it sits on;
  - primary button text 7.5 / 8.5 at rest, at least 4.6 / 5.8 hovered (shadcn's `hover:bg-primary/80` over the background or a card);
  - the soft destructive button's text at least 5.6 / 5.9 at rest and 4.7 / 4.6 hovered (`bg-destructive/10` and `/20` in light, `/20` and `/30` in dark, on the dialog footer); destructive text on the background 6.9 / 10.5;
  - a control's border (`border-input`) 3.2 / 3.5 against the background and 3.3 / 3.2 against a card.

## Commands and generated files

- `make web-install`: `pnpm --dir web install --frozen-lockfile`, and the same for `test/e2e`.
- `make web-dev`: `next dev` on the checkout's web port (`3000 + 10n` for slot `n`), through `scripts/env.sh run`, which starts the checkout's environment if needed. `make urls` prints the address.
- `make web-lint`: ESLint, `prettier --check .`, and `next typegen && tsc --noEmit`; it also checks the formatting and types of `test/e2e`.
- `make web-test`: `vitest run` (see tests.md). `make web-build`: `next build`.
- `pnpm --dir web format` applies Prettier.
- Leave generated and framework files alone: `src/components/ui/` (shadcn), `src/types/api.ts` (openapi-typescript), `pnpm-lock.yaml`, `pnpm-workspace.yaml` (all left out of Prettier), and `next-env.d.ts` and `.next/` (Next, gitignored in `web/.gitignore`).
- Commit `web/AGENTS.md`: `next dev` rewrites it on every run, so committing it keeps the tree clean. `web/CLAUDE.md` holds `@AGENTS.md`, so Claude Code reads those rules when it works in `web/`.
- A web change is done when `make web-lint`, `make web-test` and `make web-build` pass, and both themes and both locales have been looked at with `make web-dev`.

## Why

- The layout follows Bulletproof React and keeps it simple: the libraries are used directly, with no custom layers.
- Keeping what the official CLIs generate, trimmed, lets a new project reproduce the app by running the same commands.
- OKLCH lightness is perceptually even, so one hue at different lightness gives a coherent palette whose contrast can be computed before anyone looks at it.
- The generated components are never edited, so a contrast failure is fixed in the token. For example, the generated button's hover (`bg-primary/80`) dropped the text of a lighter primary to 3.5:1, and shadcn's destructive red and `--input` failed AA too; that is why these values are darker than the shadcn defaults.
- The theme provider's `text/plain` script props avoid a React 19 development warning ("Encountered a script tag", pacocoursey/next-themes#397): switching locale remounts the `[locale]` layout on the client, which renders the inline script again. The client's copy becomes an inert data block; only the server's copy, which stays executable, ever runs.
- `/` always leads to the default locale, so the URL alone decides the language.

## Where it lives

- `web/`: `package.json`, `next.config.ts`, `components.json`, `eslint.config.mjs`, `prettier.config.mjs`, `vitest.config.mts`, `messages/`, `src/app/[locale]/`, `src/app/globals.css`, `src/components/`, `src/lib/i18n/`, `src/proxy.ts`.
- `Makefile` (`web-install`, `web-dev`, `web-lint`, `web-test`, `web-build`), `scripts/env.sh` (`WEB_PORT`).
