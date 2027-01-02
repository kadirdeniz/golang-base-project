import { expect, test } from "vitest"

import en from "./en.json"
import tr from "./tr.json"

function keys(messages: object, prefix = ""): string[] {
  return Object.entries(messages).flatMap(([key, value]) =>
    typeof value === "object"
      ? keys(value, `${prefix}${key}.`)
      : [`${prefix}${key}`],
  )
}

test("en.json and tr.json have the same keys", () => {
  expect(keys(tr).sort()).toEqual(keys(en).sort())
})
