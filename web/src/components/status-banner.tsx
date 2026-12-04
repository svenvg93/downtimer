import { CircleXIcon, UnplugIcon } from "lucide-react"

import { fmtDur, fmtTime } from "@/lib/format"
import type { State } from "@/lib/api"
import { Alert, AlertAction, AlertTitle } from "@/components/ui/alert"

// StatusBanner shows the outage that is going on now, or that the app was
// closed. It renders nothing while all is well.
export function StatusBanner({
  state,
  offline,
}: {
  state: State | null
  offline: boolean
}) {
  if (offline) {
    return (
      <Alert
        variant="destructive"
        className="border-destructive/50 bg-destructive/10"
      >
        <UnplugIcon />
        <AlertTitle>
          The Downtimer app is not running. Start Downtimer again to continue
          monitoring; this page reconnects by itself.
        </AlertTitle>
      </Alert>
    )
  }
  const cur = state?.current
  if (!state || !cur) return null
  return (
    <Alert
      variant="destructive"
      className="border-destructive/50 bg-destructive/10 py-3"
    >
      <CircleXIcon />
      <AlertTitle className="text-base font-semibold">
        {state.config.target} is not reachable since {fmtTime(cur.start)} –{" "}
        {cur.reason}
      </AlertTitle>
      <AlertAction className="top-1/2 -translate-y-1/2 text-xl font-semibold tabular-nums">
        {fmtDur(cur.durationSec)}
      </AlertAction>
    </Alert>
  )
}
