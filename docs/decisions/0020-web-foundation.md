# 0020. Web foundation

Status: accepted, 2027-01-01; the theme provider wrapper and a darker light primary added with the todos screen, 2027-01-01; the contrast rule with new destructive and input tokens, `web/CLAUDE.md`, and `card` and `lib/utils.ts` removed after the branch review, 2027-01-02; the tests follow 0016's web rules, 2027-01-02.

The Next.js web app in `web/`: its stack, structure, internationalisation, theme, palette and commands. How the web app talks to the Go API, and the todos screen, are in 0021.

## Decision

### Stack

- Next.js 16.5.3 (App Router, Turbopack), React 19.3, TypeScript with `strict`, pnpm 12.16.1 (`packageManager`), Node 26 (`engines.node: 26.x`).
- Cache Components and Partial Prefetching are on (`cacheComponents`, `partialPrefetching` in `next.config.ts`), as create-next-app 16.5 generates them.
- Tailwind CSS v4 through `@tailwindcss/turbopack`, as create-next-app generates it (no PostCSS configuration).
- shadcn: CLI 4.24, `components.json` with style `base-nova` (primitives from `@base-ui/react`, the same base as the owner's projects), `lucide-react` icons, RTL off.
- next-intl 4.17 for internationalisation, next-themes 0.4.6 for the theme.
- ESLint 10 flat configuration (`eslint-config-next` core-web-vitals and typescript, `eslint-plugin-check-file`), Prettier 3 with `prettier-plugin-tailwindcss` (`semi: false`, the style shadcn generates), Vitest 5 with jsdom and Testing Library (`react`, `dom`, `user-event`).
- A dependency is added at its latest release (0017) with pnpm's default caret range; `pnpm-lock.yaml` is committed and installs use `--frozen-lockfile`. pnpm 12 stops on a dependency build script that is not listed, so `pnpm-workspace.yaml`'s `allowBuilds` lists each one as `false`; their prebuilt binaries are used.
- The app was created with the official CLIs and then trimmed (create-next-app's demo page, SVGs and README removed):
  - `pnpm create next-app@16.5.3 web --ts --tailwind --eslint --app --src-dir --import-alias "@/*" --use-pnpm --disable-git --no-react-compiler --no-agents-md --no-agent-feedback --yes`
  - in `web/`: `pnpm dlx shadcn@latest init --base base --preset nova --no-rtl --no-monorepo`, then `pnpm dlx shadcn@latest add button card dropdown-menu` (`card` was removed later, unused).
- shadcn components are added only with `pnpm dlx shadcn@latest add <name>` and are not edited by hand.

### Structure

Bulletproof React, adapted to the App Router:

```
web/
  messages/{en,tr}.json     one message file per locale
  src/
    app/[locale]/           routes only: layouts and pages compose features and shared components, no business logic
    app/globals.css         Tailwind, the shadcn tokens and the palette
    components/ui/          shadcn components, generated
    components/layouts/     shared layout pieces (header.tsx)
    components/             other shared components (theme-toggle.tsx, locale-switcher.tsx, theme-provider.tsx, query-provider.tsx)
    config/                 environment and app constants
    features/<feature>/     one folder per feature, with api/, components/, hooks/, types/, utils/ as needed
    hooks/, types/, utils/  shared code
    lib/                    preconfigured libraries: lib/i18n/ (next-intl), lib/api-client.ts (0021)
    testing/                test setup and helpers
    proxy.ts                the next-intl locale middleware (Next 16's proxy)
```

- A folder is created with its first file: `config/`, `hooks/` and `utils/` do not exist yet.
- `cn` is imported from the `cn` package everywhere, as shadcn 4.24 generates it. `lib/utils.ts`, which `shadcn init` writes as a re-export, is removed: nothing imports it, and `shadcn add` works without it.
- `proxy.ts` sits in `src/`, beside `app/`: with a `src/` directory, Next reads the proxy only from there.
- Import direction, enforced by ESLint's `import/no-restricted-paths`: shared code (`components`, `config`, `hooks`, `lib`, `types`, `utils`) → `features` → `app`. A feature never imports another feature (one zone per folder under `src/features`, read from the file system, so a new feature needs no configuration change); `features` never imports `app`; shared code never imports `features` or `app`. `testing` is not restricted.
- File and folder names under `src/` are kebab-case, enforced by `eslint-plugin-check-file`; under `src/app/` Next's folder conventions (`[locale]`, `(group)`) are allowed, and middle extensions (`.test`) are ignored.
- Imports of `src/` use `@/` (tsconfig `paths`; Vitest reads them with `resolve.tsconfigPaths`).
- No comments in code or configuration, except what a tool needs (0007).

### Internationalisation

- next-intl with i18n routing. Locales `en` (the default) and `tr`, always in the URL (`/en`, `/tr`). A path without a locale redirects to the default one (`/` → `/en`, `/todos` → `/en/todos`). Detection from `Accept-Language` and the `NEXT_LOCALE` cookie is off (`localeDetection: false`).
- `src/lib/i18n/`: `routing.ts` (`defineRouting`), `navigation.ts` (`createNavigation`: the locale-aware `Link`, `redirect`, `usePathname`, `useRouter`, `getPathname`), `request.ts` (`getRequestConfig`: the locale from `next/root-params`, a 404 for an unknown one, the messages from `messages/<locale>.json`). `next.config.ts` wires `request.ts` with `createNextIntlPlugin`.
- The root layout is `src/app/[locale]/layout.tsx`: `generateStaticParams` over the locales (Cache Components requires it, and both locales are prerendered), `<html lang>` from the locale, the title and description per locale from the messages, and `NextIntlClientProvider`, which hands the request's messages to client components.
- All UI copy is in the messages. Namespaces are camelCase (`app`, `home`, `themeToggle`, `localeSwitcher`). A language's name is written in that language (`localeSwitcher.locale`, an ICU `select`). `en.json` and `tr.json` have the same keys, checked by `messages/messages.test.ts`.
- Links and router calls inside the app use the locale-aware versions from `@/lib/i18n/navigation`.

### Theme

- next-themes' `ThemeProvider` in the root layout: `attribute="class"`, `defaultTheme="system"`, `enableSystem`, `disableTransitionOnChange`. Its inline script sets the class before the first paint, and `<html suppressHydrationWarning>` accepts the class the server did not render.
- The layout uses it through `components/theme-provider.tsx`, which passes `scriptProps={{ type: "text/plain" }}` in the browser only. Switching locale remounts the `[locale]` root layout on the client, which renders the inline script again, and React 19 logs "Encountered a script tag" in development (pacocoursey/next-themes#397). The client's copy becomes an inert data block, which React accepts; only the server's copy, which stays executable, ever runs. The owner's earlier project does the same.
- `ThemeToggle` offers light, dark and system; `LocaleSwitcher` offers English and Türkçe and replaces the locale on the current path. Both are in the header (`components/layouts/header.tsx`).

### Palette

- One colour: deep teal, OKLCH hue 185. Every shadcn token, from `--background` to `--sidebar-ring` with `--chart-1` to `--chart-5`, is defined in OKLCH for `:root` and `.dark` in `src/app/globals.css`. Components use the token names (`bg-primary`, `text-muted-foreground`), never raw colours.
- Neutrals carry a chroma of 0.002 to 0.02 at hue 185. Primary is `oklch(0.43 0.075 185)` in light (0.075 is the largest chroma sRGB holds at that lightness) and `oklch(0.74 0.11 185)` in dark; the charts are a lightness ramp of the same hue. Destructive is `oklch(0.48 0.19 27.3)` in light and `oklch(0.82 0.1 22.2)` in dark, both inside sRGB. `--input`, the border of every form control, is `oklch(0.64 0.015 185)` in light and `oklch(0.52 0.02 185)` in dark.
- The rule: every token meets WCAG AA in both themes, 4.5:1 for text and 3:1 for a control's border (WCAG 1.4.11), in every state a generated component draws, hover included. A token that fails moves; the generated component is not edited. The controller set the rule in the branch review of 2027-01-01; the owner confirms it, and the deeper light primary it led to, at the pull request (0002).
- WCAG 2 contrast, light / dark:
  - body text 17.3 / 17.0; muted text at least 5.7 / 6.3 on every surface it sits on;
  - primary button text 7.5 / 8.5 at rest, at least 4.6 / 5.8 hovered (shadcn's `hover:bg-primary/80` over the background or a card);
  - the soft destructive button's text at least 5.6 / 5.9 at rest and 4.7 / 4.6 hovered (`bg-destructive/10` and `/20` in light, `/20` and `/30` in dark, on the dialog footer); destructive text on the background 6.9 / 10.5;
  - a control's border (`border-input`) 3.2 / 3.5 against the background and 3.3 / 3.2 against a card.

### Tests

- Vitest with jsdom and Testing Library; tests sit next to the code as `*.test.ts(x)` (`messages/messages.test.ts` beside the messages). The web follows the web rules of 0016. `src/testing/` holds the setup (it unmounts rendered components and resets the MSW handlers after each test), the MSW server, the data generators and `renderWithProviders`.
- A component is rendered inside `NextIntlClientProvider` with the English messages. What it calls (`useTheme` from next-themes, `@/lib/i18n/navigation`) is replaced with `vi.mock`, and the test checks the options it offers and the call a choice makes, clicking through `@testing-library/user-event`.

### Commands

- `make web-install`: `pnpm --dir web install --frozen-lockfile`, and the same for `test/e2e` (0016).
- `make web-dev`: `next dev` on the checkout's web port, `3000 + 10n` for slot `n`, through `scripts/env.sh run` (0015), which starts the checkout's environment if needed. `make urls` prints the address.
- `make web-lint`: ESLint, `prettier --check .`, and `next typegen && tsc --noEmit` (the route types come from `next typegen`); it also checks the formatting and types of `test/e2e` (0016).
- `make web-test`: `vitest run`.
- `make web-build`: `next build`.
- `pnpm --dir web format` applies Prettier.

### Generated and framework files

- `src/components/ui/` (shadcn, left out of Prettier), `src/types/api.ts` (openapi-typescript, left out of Prettier, 0021), `pnpm-lock.yaml` and `pnpm-workspace.yaml` (pnpm, left out of Prettier), `next-env.d.ts` and `.next/` (Next, gitignored in `web/.gitignore`).
- `web/AGENTS.md` is written by `next dev` on every run; it is committed so the tree stays clean. `web/CLAUDE.md` holds `@AGENTS.md`, so Claude Code reads those rules when it works in `web/`.

### Done

A web change is done when `make web-lint`, `make web-test` and `make web-build` pass, and both themes and both locales have been looked at with `make web-dev`.

## Why

- The owner asked on 2027-01-01 for Next.js and shadcn, internationalisation and dark and light mode from the first stage, one colour with a clean palette, and a feature-based structure following Bulletproof React, kept simple: the libraries used directly, no custom layers.
- The owner's earlier Next.js project uses the same stack (shadcn on Base UI, next-intl, next-themes, Tailwind v4, ESLint with check-file and `no-restricted-paths`, Prettier, Vitest), so the reference follows it.
- Keeping what the official CLIs generate, trimmed, lets a new project reproduce the app by running the same commands.
- OKLCH lightness is perceptually even, so one hue at different lightness gives a coherent palette whose contrast can be computed before anyone looks at it.
- The light primary started at `oklch(0.52 0.09 185)`. The generated button's hover, `bg-primary/80`, then dropped its text to 3.5:1. The generated button is not edited, so the token went darker until the hover stays at AA (4.5:1) on both the background and a card. The same rule moved shadcn's destructive red (3.7:1 light and 4.3:1 dark on its soft button, lower hovered) and `--input` (1.3:1 light, 1.6:1 dark), which also made a checkbox's border visible without a class of its own.
- `/` always leads to the default locale, as the owner's requirements state; the URL alone decides the language.

## Where it lives

- `web/`: `package.json`, `next.config.ts`, `components.json`, `eslint.config.mjs`, `prettier.config.mjs`, `vitest.config.mts`, `messages/`, `src/app/[locale]/`, `src/app/globals.css`, `src/components/`, `src/lib/i18n/`, `src/proxy.ts`, `src/testing/`.
- `Makefile` (`web-install`, `web-dev`, `web-lint`, `web-test`, `web-build`), `scripts/env.sh` (`WEB_PORT`).
