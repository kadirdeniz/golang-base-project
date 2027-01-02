import { expect, test } from "@playwright/test"

test("redirects the root to English", async ({ page }) => {
  await page.goto("/")

  await expect(page).toHaveURL(/\/en$/)
})

test("switches to Turkish from the header", async ({ page }) => {
  await page.goto("/en")

  await page.getByRole("button", { name: "Change language" }).click()
  await page.getByRole("menuitemradio", { name: "Türkçe" }).click()

  await expect(page).toHaveURL(/\/tr$/)
  await expect(page.locator("html")).toHaveAttribute("lang", "tr")
})
