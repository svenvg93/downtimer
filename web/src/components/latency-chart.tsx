import { useMemo } from "react"
import {
  Area,
  CartesianGrid,
  ComposedChart,
  ReferenceArea,
  XAxis,
  YAxis,
  usePlotArea,
  useXAxisScale,
} from "recharts"

import { cn } from "@/lib/utils"
import { fmtDate, fmtDateTime, fmtMs, fmtTime, niceMax } from "@/lib/format"
import type { Bucket, State } from "@/lib/api"
import {
  Card,
  CardAction,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  ChartContainer,
  ChartTooltip,
  type ChartConfig,
} from "@/components/ui/chart"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

const MIN = 60e3
const HOUR = 60 * MIN

const DAY = 24 * HOUR

// The chart windows. Up to 60 min the app sends raw pings; longer windows get
// a summary per period (see Bucket), kept for 7 days.
export const RANGES = [
  { sec: 300, label: "5 min", tick: MIN },
  { sec: 900, label: "15 min", tick: 3 * MIN },
  { sec: 1800, label: "30 min", tick: 5 * MIN },
  { sec: 3600, label: "60 min", tick: 10 * MIN },
  { sec: 6 * 3600, label: "6 hours", tick: HOUR },
  { sec: 12 * 3600, label: "12 hours", tick: 2 * HOUR },
  { sec: 24 * 3600, label: "24 hours", tick: 3 * HOUR },
  { sec: 2 * 24 * 3600, label: "2 days", tick: 6 * HOUR },
  { sec: 7 * 24 * 3600, label: "7 days", tick: DAY },
] as const

// The ranges as Select items: the Select shows the label of the chosen value.
const rangeItems = RANGES.map((r) => ({ value: String(r.sec), label: r.label }))

const chartConfig = {
  rtt: { label: "Reply time", color: "var(--chart-1)" },
} satisfies ChartConfig

// A point on the chart: one ping, or one period (b) for long windows, drawn
// at its middle with its average. rtt is null where the area must break: at
// a timeout or a period without replies, and at a gap in the data
// (monitoring was stopped, or the app was not running).
type Point = {
  t: number
  rtt: number | null
  err?: string
  gap?: boolean
  b?: Bucket
}

type ChartData = {
  points: Point[]
  lostAt: number[] // where to mark lost pings
  okCount: number
  yMax: number
}

function withGaps(pts: Point[], maxStep: number): Point[] {
  const out: Point[] = []
  for (const p of pts) {
    const prev = out[out.length - 1]
    if (prev && p.t - prev.t > maxStep) {
      out.push({ t: (prev.t + p.t) / 2, rtt: null, gap: true })
    }
    out.push(p)
  }
  return out
}

function chartData(state: State): ChartData {
  if (state.history.length > 0) {
    const pts = state.history.map((b) => ({
      t: b.t + b.ms / 2,
      rtt: b.sent > b.lost ? b.avg : null,
      b,
    }))
    const ok = pts.filter((p) => p.rtt !== null)
    return {
      points: withGaps(pts, state.history[0].ms * 1.5),
      lostAt: pts.filter((p) => p.b.lost > 0).map((p) => p.t),
      okCount: ok.length,
      yMax: niceMax(Math.max(5, ...ok.map((p) => p.rtt ?? 0)) * 1.1),
    }
  }
  const gap = state.config.intervalMs * 3 + state.config.timeoutMs
  const pts = state.samples.map((s) => ({
    t: s.t,
    rtt: s.rtt >= 0 ? s.rtt : null,
    err: s.err,
  }))
  const ok = state.samples.filter((s) => s.rtt >= 0)
  return {
    points: withGaps(pts, gap),
    lostAt: state.samples.filter((s) => s.rtt < 0).map((s) => s.t),
    okCount: ok.length,
    yMax: niceMax(Math.max(5, ...ok.map((s) => s.rtt)) * 1.1),
  }
}

// ticks returns the x axis ticks: every 'step' ms on local time, so hours and
// days start at local midnight.
function ticks(t0: number, t1: number, step: number): number[] {
  const off = new Date(t1).getTimezoneOffset() * MIN
  const out: number[] = []
  for (let t = Math.ceil((t0 - off) / step) * step + off; t <= t1; t += step) {
    out.push(t)
  }
  return out
}

// TimeoutMarkers draws a short red bar on the baseline for every ping that
// timed out (or every period with lost pings). It renders inside the chart's SVG and uses its x scale.
function TimeoutMarkers({ times }: { times: number[] }) {
  const x = useXAxisScale()
  const area = usePlotArea()
  if (!x || !area) return null
  const base = area.y + area.height
  return (
    <g className="fill-destructive">
      {times.map((t) => {
        const px = x(t)
        if (px === undefined) return null
        return (
          <rect
            key={t}
            x={Math.round(px) - 1.5}
            y={base - 10}
            width={3}
            height={10}
            rx={1}
          />
        )
      })}
    </g>
  )
}

function TooltipBody({ point }: { point: Point }) {
  const b = point.b
  if (b) {
    return (
      <div className="grid gap-1 rounded-lg border border-border/50 bg-background px-2.5 py-1.5 text-xs shadow-xl">
        <div className="text-muted-foreground tabular-nums">
          {fmtDate(b.t)} {fmtTime(b.t, false)} – {fmtTime(b.t + b.ms, false)}
        </div>
        {b.sent > b.lost && (
          <div className="tabular-nums">
            <span className="font-medium">avg {fmtMs(b.avg)}</span>
            <span className="text-muted-foreground">
              {" "}
              · min {fmtMs(b.min)} · max {fmtMs(b.max)}
            </span>
          </div>
        )}
        <div
          className={cn(
            "tabular-nums",
            b.lost > 0
              ? "font-medium text-destructive"
              : "text-muted-foreground"
          )}
        >
          {b.lost} lost of {b.sent} pings
        </div>
      </div>
    )
  }
  return (
    <div className="grid gap-1 rounded-lg border border-border/50 bg-background px-2.5 py-1.5 text-xs shadow-xl">
      <div className="text-muted-foreground tabular-nums">
        {fmtDateTime(point.t)}
      </div>
      {point.rtt !== null ? (
        <div className="font-medium tabular-nums">{fmtMs(point.rtt)}</div>
      ) : (
        <div className="font-medium text-destructive">
          ✖ Timeout – {point.err}
        </div>
      )}
    </div>
  )
}

function Legend() {
  return (
    <div className="flex flex-wrap gap-4 text-xs font-normal text-muted-foreground">
      <span className="flex items-center gap-1.5">
        <i className="h-2.5 w-4 border-t-2 border-chart-1 bg-chart-1/20" />
        Reply time
      </span>
      <span className="flex items-center gap-1.5">
        <i className="h-2.5 w-[3px] rounded-[1px] bg-destructive" />
        Lost ping
      </span>
      <span className="flex items-center gap-1.5">
        <i className="h-2.5 w-3.5 bg-destructive/15" />
        Outage
      </span>
    </div>
  )
}

export function LatencyChart({
  state,
  windowSec,
  onWindowChange,
}: {
  state: State
  windowSec: number
  onWindowChange: (sec: number) => void
}) {
  const t1 = state.now
  const t0 = t1 - windowSec * 1000
  const range = RANGES.find((r) => r.sec === windowSec) ?? RANGES[0]

  const { points, lostAt, okCount, yMax } = useMemo(
    () => chartData(state),
    [state]
  )
  const xTicks = ticks(t0, t1, range.tick)
  // Times of day; over more than a day, ticks at midnight show the date.
  const xLabel = (t: number) =>
    windowSec > DAY / 1000 && fmtTime(t, false) === "00:00"
      ? fmtDate(t).slice(5)
      : fmtTime(t, false)
  const yTicks = [0, 1, 2, 3, 4].map((i) => (yMax * i) / 4)

  const areas = state.outages
    .map((o) => ({
      id: o.id,
      x1: Math.max(o.start, t0),
      x2: o.ongoing || !o.end ? t1 : o.end,
    }))
    .filter((a) => a.x2 >= t0)

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-x-4 gap-y-1">
          Latency (ms)
          <Legend />
        </CardTitle>
        <CardAction>
          <Select
            items={rangeItems}
            value={String(windowSec)}
            onValueChange={(v) => {
              if (v) onWindowChange(Number(v))
            }}
          >
            <SelectTrigger size="sm" className="w-32" aria-label="Time range">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {rangeItems.map((r) => (
                  <SelectItem key={r.value} value={r.value}>
                    {r.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </CardAction>
      </CardHeader>
      <CardContent>
        <ChartContainer
          config={chartConfig}
          className="aspect-auto h-64 w-full"
        >
          <ComposedChart
            data={points}
            margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
            accessibilityLayer
          >
            <CartesianGrid vertical={false} />
            <XAxis
              dataKey="t"
              type="number"
              domain={[t0, t1]}
              ticks={xTicks}
              allowDataOverflow
              tickLine={false}
              axisLine={false}
              tickMargin={8}
              tickFormatter={xLabel}
            />
            <YAxis
              type="number"
              domain={[0, yMax]}
              ticks={yTicks}
              allowDataOverflow
              tickLine={false}
              axisLine={false}
              width={56}
              tickFormatter={(v: number) =>
                (Number.isInteger(v) ? v : v.toFixed(1)) + " ms"
              }
            />
            {areas.map((a) => (
              <ReferenceArea
                key={a.id}
                x1={a.x1}
                x2={Math.max(a.x2, a.x1 + (t1 - t0) / 500)}
                fill="var(--destructive)"
                fillOpacity={0.15}
                strokeOpacity={0}
              />
            ))}
            <ChartTooltip
              isAnimationActive={false}
              cursor={{ stroke: "var(--border)" }}
              content={({ active, payload }) => {
                const point = payload?.[0]?.payload as Point | undefined
                if (!active || !point || point.gap) return null
                return <TooltipBody point={point} />
              }}
            />
            <defs>
              <linearGradient id="fill-rtt" x1="0" y1="0" x2="0" y2="1">
                <stop
                  offset="5%"
                  stopColor="var(--color-rtt)"
                  stopOpacity={0.4}
                />
                <stop
                  offset="95%"
                  stopColor="var(--color-rtt)"
                  stopOpacity={0.05}
                />
              </linearGradient>
            </defs>
            <Area
              dataKey="rtt"
              type="linear"
              stroke="var(--color-rtt)"
              strokeWidth={2}
              fill="url(#fill-rtt)"
              baseValue={0}
              dot={okCount === 1}
              activeDot={{ r: 4 }}
              connectNulls={false}
              isAnimationActive={false}
            />
            <TimeoutMarkers times={lostAt} />
          </ComposedChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}
