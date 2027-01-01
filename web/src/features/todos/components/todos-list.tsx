"use client"

import { cn } from "cn"
import { CloudAlert, ListTodo } from "lucide-react"
import { useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"

import { Button } from "@/components/ui/button"
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty"
import { Skeleton } from "@/components/ui/skeleton"
import { useTodos } from "@/features/todos/api/get-todos"
import { TodoItem } from "@/features/todos/components/todo-item"
import { TodosPagination } from "@/features/todos/components/todos-pagination"
import { toTodosQuery } from "@/features/todos/utils/todos-query"

export function TodosList() {
  const t = useTranslations("todos.list")
  const searchParams = useSearchParams()
  const query = toTodosQuery(searchParams)
  const todos = useTodos(query)

  if (todos.isPending) {
    return (
      <div aria-busy="true" className="rounded-xl border bg-card">
        {Array.from({ length: 5 }, (_, index) => (
          <div
            key={index}
            className="flex items-center gap-3 border-b px-4 py-3 last:border-0"
          >
            <Skeleton className="size-4 rounded-[4px]" />
            <div className="flex flex-1 flex-col gap-1.5">
              <Skeleton className="h-4 w-2/3" />
              <Skeleton className="h-3 w-24" />
            </div>
          </div>
        ))}
      </div>
    )
  }

  if (todos.isError) {
    return (
      <Empty className="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <CloudAlert />
          </EmptyMedia>
          <EmptyTitle>{t("errorTitle")}</EmptyTitle>
          <EmptyDescription>{t("errorDescription")}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button variant="outline" onClick={() => todos.refetch()}>
            {t("retry")}
          </Button>
        </EmptyContent>
      </Empty>
    )
  }

  const { items, total, limit } = todos.data
  const pageCount = Math.ceil(total / limit)
  const showPreviousPage = () => {
    const params = new URLSearchParams(searchParams)
    params.set("page", String(query.page - 1))
    window.history.replaceState(null, "", `?${params}`)
  }
  const filter =
    query.completed === undefined
      ? "all"
      : query.completed
        ? "completed"
        : "active"

  if (items.length === 0) {
    return (
      <Empty className="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <ListTodo />
          </EmptyMedia>
          <EmptyTitle>
            {total === 0 ? t("emptyTitle", { filter }) : t("pastLastTitle")}
          </EmptyTitle>
          <EmptyDescription>
            {total === 0
              ? t("emptyDescription", { filter })
              : t("pastLastDescription", { pageCount })}
          </EmptyDescription>
        </EmptyHeader>
        {total > 0 && (
          <EmptyContent>
            <TodosPagination page={query.page} pageCount={pageCount} />
          </EmptyContent>
        )}
      </Empty>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <ul
        aria-label={t("label")}
        aria-busy={todos.isPlaceholderData}
        className={cn(
          "rounded-xl border bg-card transition-opacity duration-200",
          todos.isPlaceholderData && "opacity-60",
        )}
      >
        {items.map((todo) => (
          <TodoItem
            key={todo.id}
            todo={todo}
            onDeleted={
              items.length === 1 && query.page > 1
                ? showPreviousPage
                : undefined
            }
          />
        ))}
      </ul>
      <div className="flex flex-col-reverse items-center gap-3 sm:flex-row sm:justify-between">
        <p className="text-sm text-muted-foreground tabular-nums">
          {t("count", { total })}
        </p>
        {pageCount > 1 && (
          <TodosPagination page={query.page} pageCount={pageCount} />
        )}
      </div>
    </div>
  )
}
