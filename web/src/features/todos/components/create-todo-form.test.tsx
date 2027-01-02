import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { NextIntlClientProvider } from "next-intl"
import { expect, test, vi } from "vitest"

import { CreateTodoForm } from "@/features/todos/components/create-todo-form"

import messages from "../../../../messages/en.json"

const mutate = vi.hoisted(() => vi.fn())

vi.mock("@/features/todos/api/create-todo", async (importOriginal) => ({
  ...(await importOriginal<
    typeof import("@/features/todos/api/create-todo")
  >()),
  useCreateTodo: () => ({ mutate, isPending: false }),
}))

test("rejects a blank title and submits a valid one", async () => {
  const user = userEvent.setup()
  render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <CreateTodoForm />
    </NextIntlClientProvider>,
  )
  const title = screen.getByRole("textbox", { name: "New todo" })

  await user.type(title, "   ")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(await screen.findByText("Enter a title.")).toBeDefined()
  expect(title.getAttribute("aria-invalid")).toBe("true")
  expect(mutate).not.toHaveBeenCalled()

  await user.clear(title)
  await user.type(title, "Buy milk")
  await user.click(screen.getByRole("button", { name: "Add" }))

  expect(mutate).toHaveBeenCalledExactlyOnceWith(
    { title: "Buy milk" },
    expect.any(Object),
  )
})
