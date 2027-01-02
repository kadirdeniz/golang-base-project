import { cleanup } from "@testing-library/react"
import { toast } from "sonner"
import { afterAll, afterEach, vi } from "vitest"

import { server } from "@/testing/mocks/server"

vi.mock("next/navigation", async (importOriginal) => ({
  ...(await importOriginal<typeof import("next/navigation")>()),
  useSearchParams: (await import("@/testing/navigation")).useSearchParams,
}))

const NativeRequest = globalThis.Request

class RelativeRequest extends NativeRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    super(
      typeof input === "string" && input.startsWith("/")
        ? new URL(input, window.location.origin).href
        : input,
      init,
    )
  }
}

globalThis.Request = RelativeRequest

window.scrollTo = () => {}

server.listen({ onUnhandledFrame: "error" })

afterEach(() => {
  cleanup()
  toast.dismiss()
  server.resetHandlers()
})

afterAll(() => {
  server.close()
})
