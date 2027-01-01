import { useTranslations } from "next-intl"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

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
        <div className="flex flex-wrap gap-3">
          <Button size="lg">{t("home.primary")}</Button>
          <Button size="lg" variant="secondary">
            {t("home.secondary")}
          </Button>
        </div>
      </section>
      <Card className="max-w-md">
        <CardHeader>
          <CardTitle>{t("home.card.title")}</CardTitle>
          <CardDescription>{t("home.card.description")}</CardDescription>
        </CardHeader>
        <CardContent>{t("home.card.content")}</CardContent>
      </Card>
    </main>
  )
}
