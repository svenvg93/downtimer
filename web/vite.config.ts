import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

// The build goes straight into the Go server package, which embeds it.
// `pnpm dev` serves the UI with hot reload and proxies /api to the running
// app on DOWNTIMER_PORT (default 8080); `make dev` starts both.
const appPort = process.env.DOWNTIMER_PORT ?? "8080"

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": resolve(import.meta.dirname, "./src"),
    },
  },
  build: {
    outDir: resolve(import.meta.dirname, "../internal/server/dist"),
    emptyOutDir: true,
    // One bundle is fine: it is served from localhost, out of the exe.
    chunkSizeWarningLimit: 1000,
  },
  server: {
    proxy: {
      "/api": `http://localhost:${appPort}`,
    },
  },
})
