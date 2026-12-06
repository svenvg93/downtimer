import { useSyncExternalStore } from "react"

export type Theme = "light" | "dark"

// index.html reads the same key before the first paint; keep the two in step.
const key = "downtimer-theme"
const system = matchMedia("(prefers-color-scheme: dark)")
const listeners = new Set<() => void>()

function saved(): Theme | null {
  try {
    const value = localStorage.getItem(key)
    return value === "light" || value === "dark" ? value : null
  } catch {
    return null
  }
}

export function currentTheme(): Theme {
  return saved() ?? (system.matches ? "dark" : "light")
}

function apply() {
  document.documentElement.classList.toggle("dark", currentTheme() === "dark")
  listeners.forEach((listener) => listener())
}

// Without a saved choice, keep following the system setting while the page is open.
system.addEventListener("change", apply)

export function setTheme(theme: Theme) {
  try {
    localStorage.setItem(key, theme)
  } catch {
    // Storage unavailable: the choice lasts until the page reloads.
    document.documentElement.classList.toggle("dark", theme === "dark")
    listeners.forEach((listener) => listener())
    return
  }
  apply()
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useTheme(): Theme {
  return useSyncExternalStore(subscribe, () =>
    document.documentElement.classList.contains("dark") ? "dark" : "light"
  )
}
