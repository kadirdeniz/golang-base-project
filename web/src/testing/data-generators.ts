import type { components } from "@/types/api"

export type Todo = components["schemas"]["todo.Response"]

export function todo(overrides: Partial<Todo> = {}): Todo {
  return {
    id: crypto.randomUUID(),
    title: "Buy milk",
    completed: false,
    createdAt: "2027-01-02T09:30:00Z",
    updatedAt: "2027-01-02T09:30:00Z",
    ...overrides,
  }
}
