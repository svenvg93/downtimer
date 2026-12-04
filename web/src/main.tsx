import { StrictMode } from "react"
import { createRoot } from "react-dom/client"

import "./index.css"
import App from "./App.tsx"

// Keep following the system light/dark setting while the page is open
// (index.html sets it before the first paint).
const dark = matchMedia("(prefers-color-scheme: dark)")
dark.addEventListener("change", (e) =>
  document.documentElement.classList.toggle("dark", e.matches)
)

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>
)
