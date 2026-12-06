import { MoonIcon, SunIcon } from "lucide-react"

import { setTheme, useTheme } from "@/lib/theme"
import { Button } from "@/components/ui/button"

export function ThemeToggle() {
  const theme = useTheme()
  const next = theme === "dark" ? "light" : "dark"
  const label = `Switch to ${next} mode`

  return (
    <Button
      variant="outline"
      size="icon"
      title={label}
      aria-label={label}
      onClick={() => setTheme(next)}
    >
      {theme === "dark" ? <SunIcon /> : <MoonIcon />}
    </Button>
  )
}
