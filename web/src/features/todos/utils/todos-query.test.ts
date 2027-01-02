import { expect, test } from "vitest"

import { toTodosQuery } from "@/features/todos/utils/todos-query"

test("applies the defaults to empty search params", () => {
  expect(toTodosQuery(new URLSearchParams())).toEqual({
    page: 1,
    limit: 20,
    sort: "createdAt",
    order: "desc",
    completed: undefined,
  })
})

test("reads every valid search param", () => {
  expect(
    toTodosQuery(
      new URLSearchParams("page=3&sort=title&order=desc&completed=true"),
    ),
  ).toEqual({
    page: 3,
    limit: 20,
    sort: "title",
    order: "desc",
    completed: true,
  })
})

test.each([
  ["createdAt", "desc"],
  ["title", "asc"],
])("orders %s %s when the order is absent", (sort, order) => {
  expect(toTodosQuery(new URLSearchParams({ sort })).order).toBe(order)
})

test("reads completed=false as the active todos", () => {
  expect(toTodosQuery(new URLSearchParams("completed=false")).completed).toBe(
    false,
  )
})

test.each([
  ["page=0"],
  ["page=-2"],
  ["page=2.5"],
  ["page=abc"],
  ["page=1000001"],
  ["sort=updatedAt"],
  ["order=up"],
  ["completed=yes"],
  ["limit=5"],
])("falls back to the defaults for %s", (search) => {
  expect(toTodosQuery(new URLSearchParams(search))).toEqual(
    toTodosQuery(new URLSearchParams()),
  )
})
