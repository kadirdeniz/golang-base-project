import { expect, test } from "@playwright/test"

const labels = {
  en: {
    newTodo: "New todo",
    add: "Add",
    all: "All",
    active: "Active",
    completed: "Completed",
    edit: (title: string) => `Edit “${title}”`,
    titleField: "Title",
    remove: (title: string) => `Delete “${title}”`,
    confirm: "Delete",
  },
  tr: {
    newTodo: "Yeni yapılacak",
    add: "Ekle",
    all: "Tümü",
    active: "Bekleyen",
    completed: "Tamamlanan",
    edit: (title: string) => `Düzenle: ${title}`,
    titleField: "Başlık",
    remove: (title: string) => `Sil: ${title}`,
    confirm: "Sil",
  },
}

for (const locale of ["en", "tr"] as const) {
  const text = labels[locale]

  test(`creates, completes, edits and deletes a todo (${locale})`, async ({
    page,
  }) => {
    const title = `e2e ${crypto.randomUUID()}`
    const edited = `${title} edited`

    await page.goto(`/${locale}/todos`)

    await page
      .getByRole("textbox", { name: text.newTodo, exact: true })
      .fill(title)
    await page.getByRole("button", { name: text.add, exact: true }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()

    const patched = page.waitForResponse(
      (response) => response.request().method() === "PATCH" && response.ok(),
    )
    await page.getByRole("checkbox", { name: title, exact: true }).click()
    await patched
    await expect(
      page.getByRole("checkbox", { name: title, exact: true }),
    ).toBeChecked()

    const filtered = page.waitForResponse((response) => {
      const url = new URL(response.url())
      return (
        url.pathname === "/api/v1/todos" &&
        url.searchParams.get("completed") === "true" &&
        response.ok()
      )
    })
    await page.getByRole("tab", { name: text.completed, exact: true }).click()
    await filtered
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()
    await page.getByRole("tab", { name: text.active, exact: true }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toHaveCount(0)
    await page.getByRole("tab", { name: text.all, exact: true }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()

    await page
      .getByRole("button", { name: text.edit(title), exact: true })
      .click()
    await page
      .getByRole("textbox", { name: text.titleField, exact: true })
      .fill(edited)
    await page
      .getByRole("textbox", { name: text.titleField, exact: true })
      .press("Enter")
    await expect(
      page.getByRole("listitem").filter({ hasText: edited }),
    ).toBeVisible()

    await page
      .getByRole("button", { name: text.remove(edited), exact: true })
      .click()
    await page
      .getByRole("alertdialog")
      .getByRole("button", { name: text.confirm, exact: true })
      .click()
    await expect(
      page.getByRole("listitem").filter({ hasText: edited }),
    ).toHaveCount(0)
  })
}
