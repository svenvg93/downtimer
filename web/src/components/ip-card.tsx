import { InfoIcon, RefreshCwIcon } from "lucide-react"

import { fmtDateTime } from "@/lib/format"
import { post, type ExternalIP } from "@/lib/api"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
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
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { EmptyRow } from "@/components/empty-row"
import { cardBody, fixedCard, ScrollBox } from "@/components/scroll-box"

export function IPCard({
  ip,
  onCheck,
}: {
  ip: ExternalIP
  onCheck: () => void
}) {
  const info = !ip.enabled
    ? "External IP check is turned off."
    : `Checked every ${ip.intervalSec} s and right after an outage ends.`

  const check = async () => {
    await post("/api/ipcheck").catch(() => {})
    onCheck()
  }

  return (
    <Card className={fixedCard}>
      <CardHeader>
        <CardTitle className="flex items-center gap-1">
          External IP changes
          <Tooltip>
            <TooltipTrigger
              render={
                <Button
                  variant="ghost"
                  size="icon-xs"
                  aria-label="About the external IP check"
                />
              }
            >
              <InfoIcon />
            </TooltipTrigger>
            <TooltipContent>{info}</TooltipContent>
          </Tooltip>
        </CardTitle>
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
      <CardContent className={cardBody}>
        <ScrollBox>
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
              {ip.changes.map((c) => (
                <TableRow key={c.t + c.new}>
                  <TableCell>{fmtDateTime(c.t)}</TableCell>
                  <TableCell>{c.old}</TableCell>
                  <TableCell>{c.new}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </ScrollBox>
      </CardContent>
    </Card>
  )
}
