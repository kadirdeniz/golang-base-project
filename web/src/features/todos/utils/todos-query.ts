import type { TodosQuery } from "@/features/todos/api/get-todos"

const sorts = ["createdAt", "title"] as const
const orders = ["asc", "desc"] as const

export function toTodosQuery(searchParams: URLSearchParams) {
  const page = Number(searchParams.get("page"))
  const sort = sorts.find((value) => value === searchParams.get("sort"))
  const order = orders.find((value) => value === searchParams.get("order"))
  const completed = searchParams.get("completed")

  return {
    page: Number.isInteger(page) && page >= 1 && page <= 1_000_000 ? page : 1,
    limit: 20,
    sort: sort ?? "createdAt",
    order: order ?? (sort === "title" ? "asc" : "desc"),
    completed:
      completed === "true" ? true : completed === "false" ? false : undefined,
  } satisfies TodosQuery
}
