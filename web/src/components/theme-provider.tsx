"use client"

import { ThemeProvider as NextThemesProvider } from "next-themes"

const scriptProps =
  typeof window === "undefined" ? undefined : { type: "text/plain" }

export function ThemeProvider(
  props: React.ComponentProps<typeof NextThemesProvider>,
) {
  return <NextThemesProvider scriptProps={scriptProps} {...props} />
}
