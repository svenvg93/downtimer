import { cn } from "@/lib/utils"
import { fmtDateTime } from "@/lib/format"
import type { LogEvent } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { cardBody, fixedCard, ScrollBox } from "@/components/scroll-table"

const levelClass: Record<string, string> = {
  down: "font-semibold text-destructive",
  up: "font-semibold text-success",
  ip: "font-semibold",
}

export function EventLog({ events }: { events: LogEvent[] }) {
  return (
    <Card className={fixedCard}>
      <CardHeader>
        <CardTitle>Event log</CardTitle>
      </CardHeader>
      <CardContent className={cardBody}>
        <ScrollBox fill>
          <ul className="flex flex-col pr-3 text-sm">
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
