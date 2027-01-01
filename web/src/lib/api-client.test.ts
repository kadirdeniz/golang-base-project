import { expect, test, vi } from "vitest"

import { ApiError, setFieldErrors } from "@/lib/api-client"

function validationError(errors: { pointer?: string; parameter?: string }[]) {
  return new ApiError(422, {
    type: "/problems/validation-error",
    title: "The request is not valid.",
    status: 422,
    requestId: "request-1",
    errors: errors.map((item) => ({ ...item, code: "invalid" })),
  })
}

test("writes the code of each body member to the form field its pointer names", () => {
  const setError = vi.fn()
  const error = new ApiError(422, {
    type: "/problems/validation-error",
    title: "The request is not valid.",
    status: 422,
    requestId: "request-1",
    errors: [
      { pointer: "#/title", code: "too_long" },
      { pointer: "#/reminder/at", code: "invalid" },
    ],
  })

  expect(setFieldErrors(error, setError)).toBe(true)
  expect(setError.mock.calls).toEqual([
    ["title", { message: "too_long" }],
    ["reminder.at", { message: "invalid" }],
  ])
})

test.each([
  [
    "a problem of another type",
    new ApiError(404, {
      type: "/problems/not-found",
      title: "The resource was not found.",
      status: 404,
      requestId: "request-1",
    }),
  ],
  ["an error that is not an API answer", new TypeError("Failed to fetch")],
  ["a query parameter", validationError([{ parameter: "page" }])],
  ["the whole body", validationError([{ pointer: "#" }])],
])("writes nothing and answers false for %s", (_, error) => {
  const setError = vi.fn()

  expect(setFieldErrors(error, setError)).toBe(false)
  expect(setError).not.toHaveBeenCalled()
})
