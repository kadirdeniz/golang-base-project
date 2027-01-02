import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { NextIntlClientProvider } from "next-intl"
import { expect, test, vi } from "vitest"

import { ThemeToggle } from "@/components/theme-toggle"

import messages from "../../messages/en.json"

const setTheme = vi.hoisted(() => vi.fn())

vi.mock("next-themes", () => ({
  useTheme: () => ({ theme: "system", setTheme }),
}))

test("offers light, dark and system and sets the chosen theme", async () => {
  const user = userEvent.setup()
  render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <ThemeToggle />
    </NextIntlClientProvider>,
  )

  await user.click(screen.getByRole("button", { name: "Change theme" }))

  const options = await screen.findAllByRole("menuitemradio")
  expect(options.map((option) => option.textContent)).toEqual([
    "Light",
    "Dark",
    "System",
  ])
  expect(
    screen.getByRole("menuitemradio", { name: "System", checked: true }),
  ).toBeDefined()

  await user.click(screen.getByRole("menuitemradio", { name: "Dark" }))

  expect(setTheme).toHaveBeenCalledExactlyOnceWith("dark")
})
