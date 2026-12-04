import { cn } from "@/lib/utils"
import { fmtDateTime } from "@/lib/format"
import type { LogEvent } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Pager, usePage } from "@/components/pager"

const PAGE_SIZE = 10

const levelClass: Record<string, string> = {
  down: "font-semibold text-destructive",
  up: "font-semibold text-success",
  ip: "font-semibold",
}

// EventLog lists the newest events (the app sends the last 500), PAGE_SIZE
// per page. The events file in the logs folder has all of them.
export function EventLog({ events }: { events: LogEvent[] }) {
  const { rows, pager } = usePage(events, PAGE_SIZE)
  return (
    <Card>
      <CardHeader>
        <CardTitle>Event log</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-1 flex-col">
        <ul className="flex flex-col text-sm">
          {rows.map((e, i) => (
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
        <Pager {...pager} className="mt-auto" />
      </CardContent>
    </Card>
  )
}
