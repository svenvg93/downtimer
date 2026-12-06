import { StrictMode } from "react"
import { createRoot } from "react-dom/client"

import "./index.css"
// Keeps following the system light/dark setting unless the user picked one
// (index.html sets it before the first paint).
import "./lib/theme"
import App from "./App.tsx"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>
)
