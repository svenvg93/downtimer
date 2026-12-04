import { useCallback, useEffect, useState } from "react"

import { fetchState, type State } from "@/lib/api"

const POLL_MS = 1000

// useDashboard polls /api/state every second for the given chart window.
// offline is true when the app stopped answering (it was closed); the last
// state stays available so the page keeps showing what it knew.
// refresh() fetches right away, e.g. after a button click.
export function useDashboard(windowSec: number) {
  const [state, setState] = useState<State | null>(null)
  const [offline, setOffline] = useState(false)
  const [nonce, setNonce] = useState(0)

  useEffect(() => {
    // A new window or a refresh restarts the loop; answers that arrive for
    // the old loop are dropped.
    let stopped = false
    let timer: ReturnType<typeof setTimeout> | undefined
    const loop = async () => {
      try {
        const s = await fetchState(windowSec)
        if (stopped) return
        setState(s)
        setOffline(false)
      } catch {
        if (stopped) return
        setOffline(true)
      }
      timer = setTimeout(loop, POLL_MS)
    }
    loop()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [windowSec, nonce])

  const refresh = useCallback(() => setNonce((n) => n + 1), [])

  return { state, offline, refresh }
}
