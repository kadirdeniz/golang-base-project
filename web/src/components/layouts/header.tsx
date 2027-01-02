import { useTranslations } from "next-intl"

import { LocaleSwitcher } from "@/components/locale-switcher"
import { ThemeToggle } from "@/components/theme-toggle"
import { Link } from "@/lib/i18n/navigation"

export function Header() {
  const t = useTranslations()

  return (
    <header className="border-b">
      <div className="mx-auto flex h-14 w-full max-w-5xl items-center justify-between gap-4 px-4">
        <div className="flex items-center gap-6">
          <Link href="/" className="font-semibold">
            {t("app.name")}
          </Link>
          <nav aria-label={t("app.navigation")}>
            <Link
              href="/todos"
              className="text-sm text-muted-foreground transition-colors hover:text-foreground"
            >
              {t("todos.title")}
            </Link>
          </nav>
        </div>
        <div className="flex items-center gap-2">
          <LocaleSwitcher />
          <ThemeToggle />
        </div>
      </div>
    </header>
  )
}
