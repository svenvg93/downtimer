import { cn } from "@/lib/utils"
import { fmtDateTime } from "@/lib/format"
import type { LogEvent } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { cardBody, fixedCard, ScrollBox } from "@/components/scroll-box"

const levelClass: Record<string, string> = {
  down: "font-semibold text-destructive",
  up: "font-semibold text-success",
  ip: "font-semibold",
}

// EventLog lists the newest events (the app sends the last 500) in a box that
// scrolls. The events file in the logs folder has all of them.
export function EventLog({ events }: { events: LogEvent[] }) {
  return (
    <Card className={fixedCard}>
      <CardHeader>
        <CardTitle>Event log</CardTitle>
      </CardHeader>
      <CardContent className={cardBody}>
        <ScrollBox>
          <ul className="flex flex-col text-sm">
            {events.map((e, i) => (
              <li
                key={`${e.t}-${i}`}
                className="flex gap-3 border-b py-1 last:border-0"
              >
                <time className="whitespace-nowrap text-muted-foreground tabular-nums">
                  {fmtDateTime(e.t)}
                </time>
                <span className={cn(levelClass[e.level])}>{e.msg}</span>
              </li>
            ))}
          </ul>
        </ScrollBox>
      </CardContent>
    </Card>
  )
}
