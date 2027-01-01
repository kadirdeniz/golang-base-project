import createClient from "openapi-fetch"
import type { FieldValues, Path, UseFormSetError } from "react-hook-form"

import type { components, paths } from "@/types/api"

type Problem = components["schemas"]["problem.Details"]

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly problem: Problem,
  ) {
    super(problem.title)
  }
}

export const api = createClient<paths>({ baseUrl: "/api/v1" })

export function setFieldErrors<T extends FieldValues>(
  error: unknown,
  setError: UseFormSetError<T>,
) {
  if (
    !(error instanceof ApiError) ||
    error.problem.type !== "/problems/validation-error"
  ) {
    return false
  }

  let written = false
  for (const { pointer, code } of error.problem.errors ?? []) {
    if (pointer?.startsWith("#/")) {
      setError(pointer.slice(2).replaceAll("/", ".") as Path<T>, {
        message: code,
      })
      written = true
    }
  }

  return written
}
