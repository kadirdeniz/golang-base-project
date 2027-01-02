import type { Metadata } from "next"
import { useTranslations } from "next-intl"
import { getTranslations } from "next-intl/server"
import { Suspense } from "react"

import { Skeleton } from "@/components/ui/skeleton"
import { CreateTodoForm } from "@/features/todos/components/create-todo-form"
import { TodosList } from "@/features/todos/components/todos-list"
import { TodosToolbar } from "@/features/todos/components/todos-toolbar"

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/todos">): Promise<Metadata> {
  const { locale } = await params
  const t = await getTranslations({ locale, namespace: "todos" })

  return {
    title: t("title"),
    robots: { index: false },
  }
}

export default function TodosPage() {
  const t = useTranslations("todos")

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 py-10">
      <h1 className="text-2xl font-semibold tracking-tight">{t("title")}</h1>
      <CreateTodoForm />
      <Suspense fallback={<Skeleton className="h-80 w-full rounded-xl" />}>
        <div className="flex flex-col gap-3">
          <TodosToolbar />
          <TodosList />
        </div>
      </Suspense>
    </main>
  )
}
