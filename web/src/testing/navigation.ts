import { useMemo, useSyncExternalStore } from "react"

const changed = "locationchange"

let patched = false

function patchHistory() {
  if (patched) {
    return
  }
  patched = true
  for (const method of ["pushState", "replaceState"] as const) {
    const original = window.history[method].bind(window.history)
    window.history[method] = (...args) => {
      original(...args)
      window.dispatchEvent(new Event(changed))
    }
  }
}

function subscribe(onChange: () => void) {
  patchHistory()
  window.addEventListener(changed, onChange)
  window.addEventListener("popstate", onChange)
  return () => {
    window.removeEventListener(changed, onChange)
    window.removeEventListener("popstate", onChange)
  }
}

function getSearch() {
  return window.location.search
}

export function useSearchParams() {
  const search = useSyncExternalStore(subscribe, getSearch, getSearch)
  return useMemo(() => new URLSearchParams(search), [search])
}
