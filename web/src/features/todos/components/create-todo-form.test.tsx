import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { HttpResponse } from "msw"
import { expect, test } from "vitest"

import { CreateTodoForm } from "@/features/todos/components/create-todo-form"
import { todo } from "@/testing/data-generators"
import { http, server } from "@/testing/mocks/server"
import { renderWithProviders } from "@/testing/test-utils"

test("rejects a blank title without sending a request", async () => {
  const user = userEvent.setup()
  renderWithProviders(<CreateTodoForm />)
  const title = screen.getByRole("textbox", { name: "New todo" })

  await user.type(title, "   ")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(await screen.findByText("Enter a title.")).toBeDefined()
  expect(title.getAttribute("aria-invalid")).toBe("true")
})

test("sends the title and clears the field", async () => {
  const user = userEvent.setup()
  let body: unknown
  server.use(
    http.post("/todos", async ({ request }) => {
      body = await request.json()
      return HttpResponse.json(todo({ title: "Buy milk" }), { status: 201 })
    }),
  )
  renderWithProviders(<CreateTodoForm />)
  const title = screen.getByRole<HTMLInputElement>("textbox", {
    name: "New todo",
  })

  await user.type(title, "Buy milk")
  await user.click(screen.getByRole("button", { name: "Add" }))

  await waitFor(() => expect(title.value).toBe(""))
  expect(body).toEqual({ title: "Buy milk" })
})

test("shows the API's 422 under the field", async () => {
  const user = userEvent.setup()
  server.use(
    http.post("/todos", () =>
      HttpResponse.json(
        {
          type: "/problems/validation-error",
          title: "Validation failed",
          status: 422,
          requestId: "r1",
          errors: [{ pointer: "#/title", code: "too_long" }],
        },
        { status: 422 },
      ),
    ),
  )
  renderWithProviders(<CreateTodoForm />)

  await user.type(screen.getByRole("textbox", { name: "New todo" }), "Buy milk")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(
    await screen.findByText("Keep the title to 200 characters or fewer."),
  ).toBeDefined()
})

test("shows a toast when the request fails", async () => {
  const user = userEvent.setup()
  server.use(
    http.post("/todos", () =>
      HttpResponse.json(
        {
          type: "/problems/internal",
          title: "Internal error",
          status: 500,
          requestId: "r2",
        },
        { status: 500 },
      ),
    ),
  )
  renderWithProviders(<CreateTodoForm />)

  await user.type(screen.getByRole("textbox", { name: "New todo" }), "Buy milk")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(
    await screen.findByText("The todo could not be added. Try again."),
  ).toBeDefined()
})
