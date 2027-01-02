import { ArrowRight } from "lucide-react"
import { useTranslations } from "next-intl"

import { Button } from "@/components/ui/button"
import { Link } from "@/lib/i18n/navigation"

export default function HomePage() {
  const t = useTranslations()

  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-10 px-4 py-16">
      <section className="flex flex-col gap-4">
        <h1 className="text-4xl font-semibold tracking-tight">
          {t("app.name")}
        </h1>
        <p className="max-w-prose text-lg text-muted-foreground">
          {t("app.description")}
        </p>
        <div>
          <Button
            size="lg"
            nativeButton={false}
            render={<Link href="/todos" />}
          >
            {t("home.open")}
            <ArrowRight data-icon="inline-end" />
          </Button>
        </div>
      </section>
    </main>
  )
}
