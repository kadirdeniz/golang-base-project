import { useMutation, useQueryClient } from "@tanstack/react-query"

import { api, ApiError } from "@/lib/api-client"

export function useDeleteTodo() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await api.DELETE("/todos/{todoId}", {
        params: { path: { todoId: id } },
      })
      if (error || !response.ok) {
        throw new ApiError(response.status, error)
      }
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["todos"] }),
  })
}
