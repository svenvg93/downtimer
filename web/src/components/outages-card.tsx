import { useState } from "react"
import { ChevronLeftIcon, ChevronRightIcon, DownloadIcon } from "lucide-react"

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
import {
  Pagination,
  PaginationContent,
  PaginationItem,
} from "@/components/ui/pagination"
import { EmptyRow } from "@/components/scroll-table"

const PAGE_SIZE = 5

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

// OutagesCard lists the outages, newest first, PAGE_SIZE per page.
export function OutagesCard({ state }: { state: State }) {
  const [page, setPage] = useState(0)
  const total = state.outages.length
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const current = Math.min(page, pages - 1) // the list can only grow, but be safe
  const first = current * PAGE_SIZE
  const rows = state.outages.slice(first, first + PAGE_SIZE)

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
            {total === 0 && (
              <EmptyRow colSpan={columns.length}>No outages so far.</EmptyRow>
            )}
            {rows.map((o) => (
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
        {total > PAGE_SIZE && (
          <div className="flex flex-wrap items-center justify-between gap-2 pt-3 text-sm text-muted-foreground">
            <span className="tabular-nums">
              Showing {first + 1}–{first + rows.length} of {total}
            </span>
            <Pagination className="mx-0 w-auto">
              <PaginationContent className="gap-2">
                <PaginationItem>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(current - 1)}
                    disabled={current === 0}
                    aria-label="Go to newer outages"
                  >
                    <ChevronLeftIcon data-icon="inline-start" />
                    Previous
                  </Button>
                </PaginationItem>
                <PaginationItem className="tabular-nums">
                  Page {current + 1} of {pages}
                </PaginationItem>
                <PaginationItem>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(current + 1)}
                    disabled={current >= pages - 1}
                    aria-label="Go to older outages"
                  >
                    Next
                    <ChevronRightIcon data-icon="inline-end" />
                  </Button>
                </PaginationItem>
              </PaginationContent>
            </Pagination>
          </div>
        )}
      </CardContent>
      <CardFooter className="text-xs break-all text-muted-foreground">
        Saved automatically to: {state.csvPath} · event log: {state.logPath}
      </CardFooter>
    </Card>
  )
}
