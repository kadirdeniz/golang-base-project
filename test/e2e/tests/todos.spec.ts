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

    await page.getByRole("textbox", { name: text.newTodo }).fill(title)
    await page.getByRole("button", { name: text.add }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()

    const patched = page.waitForResponse(
      (response) => response.request().method() === "PATCH" && response.ok(),
    )
    await page.getByRole("checkbox", { name: title }).click()
    await patched
    await expect(page.getByRole("checkbox", { name: title })).toBeChecked()

    await page.getByRole("tab", { name: text.completed }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()
    await page.getByRole("tab", { name: text.active }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toHaveCount(0)
    await page.getByRole("tab", { name: text.all }).click()
    await expect(
      page.getByRole("listitem").filter({ hasText: title }),
    ).toBeVisible()

    await page.getByRole("button", { name: text.edit(title) }).click()
    await page.getByRole("textbox", { name: text.titleField }).fill(edited)
    await page.getByRole("textbox", { name: text.titleField }).press("Enter")
    await expect(
      page.getByRole("listitem").filter({ hasText: edited }),
    ).toBeVisible()

    await page.getByRole("button", { name: text.remove(edited) }).click()
    await page
      .getByRole("alertdialog")
      .getByRole("button", { name: text.confirm })
      .click()
    await expect(
      page.getByRole("listitem").filter({ hasText: edited }),
    ).toHaveCount(0)
  })
}
