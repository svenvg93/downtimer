import { DownloadIcon } from "lucide-react"

import { cn } from "@/lib/utils"
import { fmtDateTime, fmtDur, outageIP } from "@/lib/format"
import type { State } from "@/lib/api"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { EmptyRow, ScrollBox } from "@/components/scroll-table"

const columns = [
  "#",
  "Target",
  "Started",
  "Ended",
  "Duration",
  "Missed pings",
  "Reason",
  "External IP",
]

export function OutagesCard({ state }: { state: State }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Outages</CardTitle>
        <CardAction>
          <Button
            variant="outline"
            size="sm"
            nativeButton={false}
            render={<a href="/api/outages.csv" />}
          >
            <DownloadIcon data-icon="inline-start" />
            Download CSV (Excel)
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        <ScrollBox>
          <Table className="tabular-nums">
            <TableHeader>
              <TableRow>
                {columns.map((c) => (
                  <TableHead key={c} className="text-muted-foreground">
                    {c}
                  </TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>
              {state.outages.length === 0 && (
                <EmptyRow colSpan={columns.length}>No outages so far.</EmptyRow>
              )}
              {state.outages.map((o) => (
                <TableRow
                  key={o.id}
                  className={cn(
                    o.ongoing &&
                      "bg-destructive/10 font-semibold hover:bg-destructive/15"
                  )}
                >
                  <TableCell>{o.id}</TableCell>
                  <TableCell>{o.target}</TableCell>
                  <TableCell>{fmtDateTime(o.start)}</TableCell>
                  <TableCell>
                    {o.ongoing || !o.end ? "ongoing…" : fmtDateTime(o.end)}
                  </TableCell>
                  <TableCell>{fmtDur(o.durationSec)}</TableCell>
                  <TableCell>{o.missed}</TableCell>
                  <TableCell className="whitespace-normal">
                    {o.reason}
                    {o.note ? ` (${o.note})` : ""}
                  </TableCell>
                  <TableCell className="whitespace-normal">
                    {outageIP(o)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </ScrollBox>
      </CardContent>
      <CardFooter className="text-xs break-all text-muted-foreground">
        Saved automatically to: {state.csvPath} · event log: {state.logPath}
      </CardFooter>
    </Card>
  )
}
