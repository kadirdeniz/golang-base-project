import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { NextIntlClientProvider } from "next-intl"
import { expect, test, vi } from "vitest"

import { LocaleSwitcher } from "@/components/locale-switcher"

import messages from "../../messages/en.json"

const replace = vi.hoisted(() => vi.fn())

vi.mock("@/lib/i18n/navigation", () => ({
  usePathname: () => "/todos",
  useRouter: () => ({ replace }),
}))

test("offers English and Turkish and switches to the chosen locale on the same path", async () => {
  const user = userEvent.setup()
  render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <LocaleSwitcher />
    </NextIntlClientProvider>,
  )

  await user.click(screen.getByRole("button", { name: "Change language" }))

  const options = await screen.findAllByRole("menuitemradio")
  expect(options.map((option) => option.textContent)).toEqual([
    "English",
    "Türkçe",
  ])
  expect(
    screen.getByRole("menuitemradio", { name: "English", checked: true }),
  ).toBeDefined()

  await user.click(screen.getByRole("menuitemradio", { name: "Türkçe" }))

  expect(replace).toHaveBeenCalledExactlyOnceWith("/todos", { locale: "tr" })
})

test("keeps the search params when it switches the locale", async () => {
  const user = userEvent.setup()
  window.history.pushState(null, "", "/en/todos?page=2&sort=title")
  render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <LocaleSwitcher />
    </NextIntlClientProvider>,
  )

  await user.click(screen.getByRole("button", { name: "Change language" }))
  await user.click(await screen.findByRole("menuitemradio", { name: "Türkçe" }))

  expect(replace).toHaveBeenCalledExactlyOnceWith("/todos?page=2&sort=title", {
    locale: "tr",
  })
})
