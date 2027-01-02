import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import { NextIntlClientProvider } from "next-intl"
import type { ReactElement } from "react"

import { Toaster } from "@/components/ui/sonner"

import en from "../../messages/en.json"
import tr from "../../messages/tr.json"

const messages = { en, tr }

type Options = { locale?: "en" | "tr"; url?: string }

export function renderWithProviders(
  ui: ReactElement,
  { locale = "en", url = "/en/todos" }: Options = {},
) {
  window.history.replaceState(null, "", url)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  return render(
    <NextIntlClientProvider locale={locale} messages={messages[locale]}>
      <QueryClientProvider client={queryClient}>
        {ui}
        <Toaster />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  )
}
