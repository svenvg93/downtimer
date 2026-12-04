import { RefreshCwIcon } from "lucide-react"

import { fmtDateTime } from "@/lib/format"
import { post, type ExternalIP } from "@/lib/api"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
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
import { EmptyRow } from "@/components/empty-row"
import { Pager, usePage } from "@/components/pager"

const PAGE_SIZE = 5

export function IPCard({
  ip,
  onCheck,
}: {
  ip: ExternalIP
  onCheck: () => void
}) {
  const info = !ip.enabled
    ? "External IP check is turned off."
    : (ip.current && ip.since
        ? `Current external IP ${ip.current}, seen since ${fmtDateTime(ip.since)}. `
        : "") +
      `Checked every ${ip.intervalSec} s and right after an outage ends.`

  const { rows, pager } = usePage(ip.changes, PAGE_SIZE)

  const check = async () => {
    await post("/api/ipcheck").catch(() => {})
    onCheck()
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>External IP changes</CardTitle>
        <CardDescription>{info}</CardDescription>
        <CardAction>
          <Button
            variant="outline"
            size="sm"
            onClick={check}
            disabled={!ip.enabled}
          >
            <RefreshCwIcon data-icon="inline-start" />
            Check now
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-1 flex-col">
        <Table className="tabular-nums">
          <TableHeader>
            <TableRow>
              <TableHead className="text-muted-foreground">
                Changed at
              </TableHead>
              <TableHead className="text-muted-foreground">Old IP</TableHead>
              <TableHead className="text-muted-foreground">New IP</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {ip.changes.length === 0 && (
              <EmptyRow colSpan={3}>No changes so far.</EmptyRow>
            )}
            {rows.map((c) => (
              <TableRow key={c.t + c.new}>
                <TableCell>{fmtDateTime(c.t)}</TableCell>
                <TableCell>{c.old}</TableCell>
                <TableCell>{c.new}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <Pager {...pager} className="mt-auto" />
      </CardContent>
    </Card>
  )
}
