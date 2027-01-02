import { defineConfig } from "vitest/config"

export default defineConfig({
  resolve: {
    tsconfigPaths: true,
  },
  test: {
    env: { TZ: "UTC" },
    environment: "jsdom",
    setupFiles: ["./src/testing/setup-tests.ts"],
  },
})
