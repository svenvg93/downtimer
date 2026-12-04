import type { Outage } from "@/lib/api"

const pad = (n: number, l = 2) => String(n).padStart(l, "0")

export function fmtTime(ms: number, secs = true): string {
  const d = new Date(ms)
  return (
    pad(d.getHours()) +
    ":" +
    pad(d.getMinutes()) +
    (secs ? ":" + pad(d.getSeconds()) : "")
  )
}

export function fmtDate(ms: number): string {
  const d = new Date(ms)
  return d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate())
}

export function fmtDateTime(ms: number): string {
  const d = new Date(ms)
  return (
    d.getFullYear() +
    "-" +
    pad(d.getMonth() + 1) +
    "-" +
    pad(d.getDate()) +
    " " +
    fmtTime(ms)
  )
}

export function fmtDur(sec: number): string {
  sec = Math.max(0, sec)
  if (sec < 60) return sec.toFixed(1) + "s"
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = Math.floor(sec % 60)
  return h ? `${h}h ${m}m ${s}s` : `${m}m ${s}s`
}

export const fmtMs = (v: number) =>
  v < 10 ? v.toFixed(1) + " ms" : Math.round(v) + " ms"

// outageIP describes the external IP before and after an outage.
export function outageIP(o: Outage): string {
  const before = o.ipBefore || "unknown"
  if (o.ongoing) return before
  if (o.ipPending) return before + " → checking…"
  if (o.ipChanged === "no") return before + " (unchanged)"
  if (o.ipChanged === "yes") return before + " → " + o.ipAfter + " (changed)"
  if (!o.ipBefore && !o.ipAfter) return "–"
  return before + " → " + (o.ipAfter || "unknown")
}

// niceMax rounds a latency up to a tidy top value for the chart's y axis.
export function niceMax(v: number): number {
  const steps = [
    5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000, 10000,
  ]
  for (const st of steps) if (v <= st) return st
  return Math.ceil(v / 1000) * 1000
}
