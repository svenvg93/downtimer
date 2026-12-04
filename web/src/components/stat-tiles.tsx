import { cn } from "@/lib/utils"
import { fmtDur, fmtMs, fmtTime } from "@/lib/format"
import type { State } from "@/lib/api"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
} from "@/components/ui/card"

type Tile = { label: string; value: string; sub: string; small?: boolean }

function tiles(s: State): Tile[] {
  const lastOk = s.lastErr === "" && s.sent > 0
  const replies = s.sent - s.lost
  const mine = s.outages.filter((o) => o.target === s.config.target)
  const longest = mine.reduce((m, o) => Math.max(m, o.durationSec), 0)
  const ip = s.externalIp

  let ipValue = "off"
  let ipSub = "start with -ipcheck 60 to enable"
  if (ip.enabled) {
    ipValue = ip.current || (ip.lastErr ? "unknown" : "checking…")
    ipSub = ip.lastErr
      ? "check failed – " + ip.lastErr
      : ip.lastCheck
        ? `checked ${fmtTime(ip.lastCheck)} · ${ip.changes.length} change${ip.changes.length === 1 ? "" : "s"}`
        : ""
  }

  return [
    {
      label: "Latency now",
      value: s.sent === 0 ? "–" : lastOk ? fmtMs(s.lastRtt) : "Timeout",
      sub: lastOk ? "" : s.lastErr,
    },
    {
      label: "Average latency",
      value: replies > 0 ? fmtMs(s.avgRtt) : "–",
      sub: replies > 0 ? `min ${fmtMs(s.minRtt)} · max ${fmtMs(s.maxRtt)}` : "",
    },
    {
      label: "Packet loss",
      value: s.sent ? s.lossPct.toFixed(s.lossPct < 10 ? 2 : 1) + "%" : "–",
      sub: `${s.lost} lost of ${s.sent} sent`,
    },
    {
      label: "Outages",
      value: String(s.outageCount),
      sub: mine.length ? "longest " + fmtDur(longest) : "",
    },
    {
      label: "Total downtime",
      value: fmtDur(s.totalDownSec),
      sub:
        s.monitoringSec > 0
          ? "available " +
            Math.max(0, 100 - (100 * s.totalDownSec) / s.monitoringSec).toFixed(
              3
            ) +
            "%"
          : "",
    },
    {
      label: "Monitoring for",
      value: fmtDur(s.monitoringSec),
      sub: s.running ? "every " + s.config.intervalMs + " ms" : "stopped",
    },
    { label: "External IP", value: ipValue, sub: ipSub, small: true },
  ]
}

export function StatTiles({ state }: { state: State }) {
  return (
    <div className="grid grid-cols-[repeat(auto-fit,minmax(140px,1fr))] gap-3">
      {tiles(state).map((t) => (
        <Card key={t.label} size="sm" className="gap-1">
          <CardHeader>
            <CardDescription className="text-xs">{t.label}</CardDescription>
          </CardHeader>
          <CardContent
            className={cn(
              "font-heading text-2xl leading-8 font-semibold tabular-nums",
              t.small && "text-base wrap-anywhere"
            )}
          >
            {t.value}
          </CardContent>
          <CardFooter className="mt-auto border-t-0 bg-transparent pt-0 text-xs text-muted-foreground tabular-nums">
            {t.sub || " "}
          </CardFooter>
        </Card>
      ))}
    </div>
  )
}
