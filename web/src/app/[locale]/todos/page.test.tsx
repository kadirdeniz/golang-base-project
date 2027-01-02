import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, test } from "vitest"

import { type Todo, todo } from "@/testing/data-generators"
import { http, server } from "@/testing/mocks/server"
import { renderWithProviders } from "@/testing/test-utils"

import TodosPage from "./page"

function problem(
  status: 422 | 500,
  errors?: { pointer: string; code: string }[],
) {
  return {
    type: status === 422 ? "/problems/validation-error" : "/problems/internal",
    title: status === 422 ? "Validation failed" : "Internal error",
    status,
    requestId: "r1",
    errors,
  }
}

function gate() {
  return Promise.withResolvers<void>()
}

function listTodos(
  respond: (params: URLSearchParams) => { items: Todo[]; total: number },
) {
  const requests: URLSearchParams[] = []
  const handler = http.get("/todos", ({ request, response }) => {
    const params = new URL(request.url).searchParams
    requests.push(params)
    const { items, total } = respond(params)
    return response(200).json({
      items,
      total,
      page: Number(params.get("page") ?? 1),
      limit: 20,
    })
  })

  return { handler, requests, last: () => requests[requests.length - 1] }
}

test("shows the first page with each todo's added date and the count", async () => {
  const list = listTodos(() => ({
    items: [todo({ title: "Buy milk", createdAt: "2027-01-02T09:30:00Z" })],
    total: 1,
  }))
  server.use(list.handler)
  renderWithProviders(<TodosPage />)

  const todos = within(await screen.findByRole("list", { name: "Todos" }))

  expect(await todos.findAllByRole("listitem")).toHaveLength(1)
  expect(todos.getByText("Buy milk")).toBeDefined()
  expect(todos.getByText("Added Jan 2, 2027")).toBeDefined()
  expect(screen.getByText("1 todo")).toBeDefined()
})

test("shows the empty state when there are no todos", async () => {
  server.use(listTodos(() => ({ items: [], total: 0 })).handler)
  renderWithProviders(<TodosPage />)

  expect(await screen.findByText("No todos yet")).toBeDefined()
})

test("shows a loading state until the todos arrive", async () => {
  const release = gate()
  server.use(
    http.get("/todos", async ({ response }) => {
      await release.promise
      return response(200).json({
        items: [todo({ title: "Buy milk" })],
        total: 1,
        page: 1,
        limit: 20,
      })
    }),
  )
  const { container } = renderWithProviders(<TodosPage />)

  expect(container.querySelector('[aria-busy="true"]')).not.toBeNull()
  expect(screen.queryByRole("list", { name: "Todos" })).toBeNull()

  release.resolve()

  expect(await screen.findByRole("list", { name: "Todos" })).toBeDefined()
  expect(container.querySelector('[aria-busy="true"]')).toBeNull()
})

test("shows the error state and loads again on retry", async () => {
  const user = userEvent.setup()
  let calls = 0
  server.use(
    http.get("/todos", ({ response }) => {
      calls++
      if (calls === 1) {
        return response(500).json(problem(500))
      }
      return response(200).json({
        items: [todo({ title: "Buy milk" })],
        total: 1,
        page: 1,
        limit: 20,
      })
    }),
  )
  renderWithProviders(<TodosPage />)

  expect(
    await screen.findByText("Your todos could not be loaded"),
  ).toBeDefined()

  await user.click(screen.getByRole("button", { name: "Try again" }))

  expect(await screen.findByText("Buy milk")).toBeDefined()
})

test("filters by completion and goes back to the first page", async () => {
  const user = userEvent.setup()
  const item = todo()
  const list = listTodos(() => ({ items: [item], total: 1 }))
  server.use(list.handler)
  renderWithProviders(<TodosPage />, { url: "/en/todos?page=2" })
  await screen.findByRole("list", { name: "Todos" })
  expect(list.last().get("page")).toBe("2")

  await user.click(screen.getByRole("tab", { name: "Completed" }))

  await waitFor(() => expect(list.last().get("completed")).toBe("true"))
  expect(list.last().get("page")).toBe("1")
  expect(window.location.search).toBe("?completed=true")

  await user.click(screen.getByRole("tab", { name: "Active" }))

  await waitFor(() => expect(list.last().get("completed")).toBe("false"))
})

test("sorts by title from A to Z, then reverses the order", async () => {
  const user = userEvent.setup()
  const item = todo()
  const list = listTodos(() => ({ items: [item], total: 45 }))
  server.use(list.handler)
  renderWithProviders(<TodosPage />, { url: "/en/todos?page=2&order=desc" })
  await screen.findByRole("list", { name: "Todos" })
  expect(list.last().get("page")).toBe("2")
  expect(list.last().get("order")).toBe("desc")

  await user.click(screen.getByRole("combobox", { name: "Sort by" }))
  await user.click(await screen.findByRole("option", { name: "Title" }))

  await waitFor(() => expect(list.last().get("sort")).toBe("title"))
  expect(list.last().get("page")).toBe("1")
  expect(list.last().get("order")).toBe("asc")
  expect(window.location.search).toBe("?sort=title")
  expect(screen.getByRole("button", { name: /A to Z/ })).toBeDefined()

  await user.click(screen.getByRole("button", { name: /A to Z/ }))

  await waitFor(() => expect(list.last().get("order")).toBe("desc"))
  expect(list.last().get("page")).toBe("1")
  expect(window.location.search).toBe("?sort=title&order=desc")
  expect(screen.getByRole("button", { name: /Z to A/ })).toBeDefined()
})

test("moves to another page and keeps the current one on screen while it loads", async () => {
  const user = userEvent.setup()
  const release = gate()
  server.use(
    http.get("/todos", async ({ request, response }) => {
      const page = new URL(request.url).searchParams.get("page")
      if (page === "2") {
        await release.promise
      }
      return response(200).json({
        items: [todo({ title: page === "2" ? "Second page" : "First page" })],
        total: 45,
        page: Number(page ?? 1),
        limit: 20,
      })
    }),
  )
  renderWithProviders(<TodosPage />)
  await screen.findByText("First page")

  await user.click(screen.getByRole("button", { name: "Page 2" }))

  const list = screen.getByRole("list", { name: "Todos" })
  await waitFor(() => expect(list.getAttribute("aria-busy")).toBe("true"))
  expect(within(list).getByText("First page")).toBeDefined()
  expect(window.location.search).toContain("page=2")

  release.resolve()

  expect(await screen.findByText("Second page")).toBeDefined()
  expect(screen.queryByText("First page")).toBeNull()
})

test("shows the previous page after deleting the last todo on a later page", async () => {
  const user = userEvent.setup()
  const last = todo({ title: "Last one" })
  const deleted: string[] = []
  const list = listTodos((params) =>
    params.get("page") === "2"
      ? { items: [todo({ title: "Page two" })], total: 40 }
      : { items: [last], total: 41 },
  )
  server.use(
    list.handler,
    http.delete("/todos/{todoId}", ({ params, response }) => {
      deleted.push(params.todoId)
      return response(204).empty()
    }),
  )
  renderWithProviders(<TodosPage />, { url: "/en/todos?page=3" })

  await user.click(
    await screen.findByRole("button", { name: "Delete “Last one”" }),
  )
  const dialog = await screen.findByRole("alertdialog")
  await user.click(within(dialog).getByRole("button", { name: "Delete" }))

  expect(await screen.findByText("Page two")).toBeDefined()
  expect(deleted).toEqual([last.id])
  expect(window.location.search).toContain("page=2")
  expect(list.requests.some((params) => params.get("page") === "2")).toBe(true)
})

test("completes a todo", async () => {
  const user = userEvent.setup()
  const item = todo({ title: "Buy milk" })
  let current = item
  let body: unknown
  const list = listTodos(() => ({ items: [current], total: 1 }))
  server.use(
    list.handler,
    http.patch("/todos/{todoId}", async ({ request, response }) => {
      body = await request.json()
      current = { ...item, completed: true }
      return response(200).json(current)
    }),
  )
  renderWithProviders(<TodosPage />)

  await user.click(await screen.findByRole("checkbox", { name: "Buy milk" }))

  await waitFor(() => expect(list.requests).toHaveLength(2))
  expect(body).toEqual({ completed: true })
  await waitFor(() =>
    expect(
      screen
        .getByRole("checkbox", { name: "Buy milk" })
        .getAttribute("aria-checked"),
    ).toBe("true"),
  )
})

test("shows the new state at once and restores it when completing fails", async () => {
  const user = userEvent.setup()
  const release = gate()
  const item = todo({ title: "Buy milk" })
  server.use(
    listTodos(() => ({ items: [item], total: 1 })).handler,
    http.patch("/todos/{todoId}", async ({ response }) => {
      await release.promise
      return response(500).json(problem(500))
    }),
  )
  renderWithProviders(<TodosPage />)
  const checkbox = await screen.findByRole("checkbox", { name: "Buy milk" })

  await user.click(checkbox)

  await waitFor(() =>
    expect(checkbox.getAttribute("aria-checked")).toBe("true"),
  )

  release.resolve()

  expect(
    await screen.findByText("The todo could not be updated. Try again."),
  ).toBeDefined()
  await waitFor(() =>
    expect(checkbox.getAttribute("aria-checked")).toBe("false"),
  )
})

test("saves an edited title with Enter and discards it with Escape", async () => {
  const user = userEvent.setup()
  let current = todo({ title: "Buy milk" })
  const bodies: unknown[] = []
  server.use(
    listTodos(() => ({ items: [current], total: 1 })).handler,
    http.patch("/todos/{todoId}", async ({ request, response }) => {
      const body = await request.json()
      bodies.push(body)
      current = { ...current, ...body }
      return response(200).json(current)
    }),
  )
  renderWithProviders(<TodosPage />)

  await user.click(
    await screen.findByRole("button", { name: "Edit “Buy milk”" }),
  )
  const title = screen.getByRole("textbox", { name: "Title" })
  await user.clear(title)
  await user.type(title, "Buy oat milk{Enter}")

  expect(await screen.findByText("Buy oat milk")).toBeDefined()
  expect(bodies).toEqual([{ title: "Buy oat milk" }])

  await user.click(screen.getByRole("button", { name: "Edit “Buy oat milk”" }))
  await user.type(screen.getByRole("textbox", { name: "Title" }), " and bread")
  await user.keyboard("{Escape}")

  expect(screen.queryByRole("textbox", { name: "Title" })).toBeNull()
  expect(screen.getByText("Buy oat milk")).toBeDefined()
  expect(bodies).toHaveLength(1)
})

test("shows the API's 422 under an edited title", async () => {
  const user = userEvent.setup()
  const item = todo({ title: "Buy milk" })
  server.use(
    listTodos(() => ({ items: [item], total: 1 })).handler,
    http.patch("/todos/{todoId}", ({ response }) =>
      response(422).json(
        problem(422, [{ pointer: "#/title", code: "too_long" }]),
      ),
    ),
  )
  renderWithProviders(<TodosPage />)

  await user.click(
    await screen.findByRole("button", { name: "Edit “Buy milk”" }),
  )
  await user.type(
    screen.getByRole("textbox", { name: "Title" }),
    " again{Enter}",
  )

  expect(
    await screen.findByText("Keep the title to 200 characters or fewer."),
  ).toBeDefined()
})

test("deletes a todo only after confirming", async () => {
  const user = userEvent.setup()
  const item = todo({ title: "Buy milk" })
  const deleted: string[] = []
  const list = listTodos(() => ({ items: [item], total: 1 }))
  server.use(
    list.handler,
    http.delete("/todos/{todoId}", ({ params, response }) => {
      deleted.push(params.todoId)
      return response(204).empty()
    }),
  )
  renderWithProviders(<TodosPage />)

  await user.click(
    await screen.findByRole("button", { name: "Delete “Buy milk”" }),
  )
  await user.click(
    within(await screen.findByRole("alertdialog")).getByRole("button", {
      name: "Cancel",
    }),
  )
  await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull())
  expect(deleted).toEqual([])

  await user.click(screen.getByRole("button", { name: "Delete “Buy milk”" }))
  await user.click(
    within(await screen.findByRole("alertdialog")).getByRole("button", {
      name: "Delete",
    }),
  )

  await waitFor(() => expect(list.requests).toHaveLength(2))
  expect(deleted).toEqual([item.id])
})

test("adds a todo and refreshes the list", async () => {
  const user = userEvent.setup()
  const todos: Todo[] = []
  const list = listTodos(() => ({ items: todos, total: todos.length }))
  server.use(
    list.handler,
    http.post("/todos", async ({ request, response }) => {
      const { title } = await request.json()
      const created = todo({ title })
      todos.push(created)
      return response(201).json(created)
    }),
  )
  renderWithProviders(<TodosPage />)
  await screen.findByText("No todos yet")

  await user.type(screen.getByRole("textbox", { name: "New todo" }), "Buy milk")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(await screen.findByText("Buy milk")).toBeDefined()
  expect(list.requests).toHaveLength(2)
})
