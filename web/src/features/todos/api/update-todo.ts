import { useMutation, useQueryClient } from "@tanstack/react-query"

import { api, ApiError } from "@/lib/api-client"
import type { components } from "@/types/api"

type UpdateTodoVariables = components["schemas"]["todo.UpdateRequest"] & {
  id: string
}

export function useUpdateTodo() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async ({ id, ...body }: UpdateTodoVariables) => {
      const { data, error, response } = await api.PATCH("/todos/{todoId}", {
        params: { path: { todoId: id } },
        body,
      })
      if (error || !response.ok) {
        throw new ApiError(response.status, error)
      }

      return data
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["todos"] }),
  })
}
