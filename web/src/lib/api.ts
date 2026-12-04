// Types mirror the JSON from internal/server (stateResponse) and
// internal/monitor/state.go. Times are unix milliseconds.

export type Config = {
  target: string
  intervalMs: number
  timeoutMs: number
  failThreshold: number
}

export type Sample = {
  t: number
  rtt: number // ms, -1 when the ping failed
  err?: string
}

// Bucket summarises the pings of a period (ms long, starting at t). Long chart
// windows get these instead of raw samples. min/avg/max are 0 when nothing
// replied.
export type Bucket = {
  t: number
  ms: number
  sent: number
  lost: number
  min: number
  avg: number
  max: number
}

export type Outage = {
  id: number
  target: string
  start: number
  end?: number
  ongoing: boolean
  durationSec: number
  missed: number
  reason: string
  note?: string
  ipBefore: string
  ipAfter: string
  ipPending: boolean
  ipChanged: string // "yes", "no" or ""
}

export type LogEvent = {
  t: number
  level: string // info, down, up, ip
  msg: string
}

export type IPChange = {
  t: number
  old: string
  new: string
}

export type ExternalIP = {
  enabled: boolean
  intervalSec: number
  current: string
  since?: number
  lastCheck?: number
  lastErr?: string
  changes: IPChange[]
}

export type Status = "up" | "down" | "stopped" | "waiting" | "unstable"

export type State = {
  now: number
  running: boolean
  config: Config
  status: Status
  lastRtt: number
  lastErr: string
  sent: number
  lost: number
  lossPct: number
  minRtt: number
  avgRtt: number
  maxRtt: number
  outageCount: number
  totalDownSec: number
  monitoringSec: number
  current: Outage | null
  samples: Sample[] // raw pings, for short windows
  history: Bucket[] // per period, for long windows (samples is then empty)
  outages: Outage[]
  events: LogEvent[]
  csvPath: string
  logPath: string
  externalIp: ExternalIP
  version: string
}

export async function fetchState(windowSec: number): Promise<State> {
  const r = await fetch("/api/state?window=" + windowSec, { cache: "no-store" })
  if (!r.ok) throw new Error(r.statusText)
  return r.json()
}

// post calls an API action. The X-Downtimer header is what the server checks
// to know the request comes from this page and not from another website.
export async function post(path: string, body?: unknown): Promise<void> {
  const r = await fetch(path, {
    method: "POST",
    headers: { "X-Downtimer": "1", "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!r.ok) throw new Error((await r.text()).trim())
}
