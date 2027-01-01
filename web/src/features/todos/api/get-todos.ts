import { keepPreviousData, queryOptions, useQuery } from "@tanstack/react-query"

import { api, ApiError } from "@/lib/api-client"
import type { paths } from "@/types/api"

export type TodosQuery = NonNullable<
  paths["/todos"]["get"]["parameters"]["query"]
>

export function getTodosQueryOptions(query: TodosQuery) {
  return queryOptions({
    queryKey: ["todos", query],
    queryFn: async () => {
      const { data, error, response } = await api.GET("/todos", {
        params: { query },
      })
      if (error || !response.ok) {
        throw new ApiError(response.status, error)
      }

      return data
    },
  })
}

export function useTodos(query: TodosQuery) {
  return useQuery({
    ...getTodosQueryOptions(query),
    placeholderData: keepPreviousData,
  })
}
