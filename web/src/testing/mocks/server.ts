import { createOpenApiHttp } from "openapi-msw"
import { setupServer } from "msw/node"

import type { paths } from "@/types/api"

export const server = setupServer()

export const http = createOpenApiHttp<paths>({ baseUrl: "/api/v1" })
