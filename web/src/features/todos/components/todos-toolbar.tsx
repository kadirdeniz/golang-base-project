"use client"

import { ArrowDownUp } from "lucide-react"
import { useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"

import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { toTodosQuery } from "@/features/todos/utils/todos-query"

const filters = ["all", "active", "completed"] as const
const sorts = ["createdAt", "title"] as const

export function TodosToolbar() {
  const t = useTranslations("todos.toolbar")
  const searchParams = useSearchParams()
  const query = toTodosQuery(searchParams)
  const filter =
    query.completed === undefined
      ? "all"
      : query.completed
        ? "completed"
        : "active"

  function show(changes: Record<string, string | null>) {
    const params = new URLSearchParams(searchParams)
    params.delete("page")
    for (const [key, value] of Object.entries(changes)) {
      if (value === null) {
        params.delete(key)
      } else {
        params.set(key, value)
      }
    }
    window.history.pushState(
      null,
      "",
      params.size ? `?${params}` : window.location.pathname,
    )
  }

  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <Tabs
        value={filter}
        onValueChange={(value) =>
          show({
            completed: value === "all" ? null : String(value === "completed"),
          })
        }
      >
        <TabsList aria-label={t("filter")}>
          {filters.map((value) => (
            <TabsTrigger key={value} value={value} className="px-3">
              {t(value)}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
      <div className="flex items-center gap-2">
        <Select
          value={query.sort}
          onValueChange={(value) => show({ sort: value, order: null })}
          items={sorts.map((value) => ({ value, label: t(value) }))}
        >
          <SelectTrigger aria-label={t("sort")}>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {sorts.map((value) => (
              <SelectItem key={value} value={value}>
                {t(value)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button
          variant="outline"
          onClick={() =>
            show({ order: query.order === "asc" ? "desc" : "asc" })
          }
        >
          <ArrowDownUp data-icon="inline-start" />
          <span className="sr-only">{t("order")}</span>
          {t(`orders.${query.sort}`, { order: query.order })}
        </Button>
      </div>
    </div>
  )
}
