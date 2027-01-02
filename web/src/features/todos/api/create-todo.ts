import { useMutation, useQueryClient } from "@tanstack/react-query"
import { z } from "zod"

import { api, ApiError } from "@/lib/api-client"

export const createTodoInputSchema = z.object({
  title: z
    .string()
    .refine((title) => title.trim() !== "", "required")
    .refine((title) => [...title].length <= 200, "too_long"),
})

export type CreateTodoInput = z.infer<typeof createTodoInputSchema>

export function useCreateTodo() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (body: CreateTodoInput) => {
      const { data, error, response } = await api.POST("/todos", { body })
      if (error || !response.ok) {
        throw new ApiError(response.status, error)
      }

      return data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["todos"] }),
  })
}
