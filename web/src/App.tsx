import { useEffect, useState } from "react"

import { useDashboard } from "@/hooks/use-dashboard"
import { AppHeader } from "@/components/app-header"
import { EventLog } from "@/components/event-log"
import { IPCard } from "@/components/ip-card"
import { LatencyChart } from "@/components/latency-chart"
import { OutagesCard } from "@/components/outages-card"
import { SettingsCard } from "@/components/settings-card"
import { StatTiles } from "@/components/stat-tiles"
import { StatusBanner } from "@/components/status-banner"

export function App() {
  const [windowSec, setWindowSec] = useState(300)
  const { state, offline, refresh } = useDashboard(windowSec)

  useEffect(() => {
    if (!state) return
    document.title = (state.status === "down" ? "✖ DOWN – " : "") + "Downtimer"
  }, [state])

  return (
    <>
      <AppHeader state={state} offline={offline} onChange={refresh} />
      <main className="flex flex-col gap-4 px-6 pt-5 pb-10">
        <StatusBanner state={state} offline={offline} />
        <SettingsCard
          config={state?.config}
          running={offline ? undefined : state?.running}
          onChange={refresh}
        />
        {state && (
          <>
            <StatTiles state={state} />
            <LatencyChart
              state={state}
              windowSec={windowSec}
              onWindowChange={setWindowSec}
            />
            <OutagesCard state={state} />
            <div className="grid gap-4 lg:grid-cols-2">
              <IPCard ip={state.externalIp} onCheck={refresh} />
              <EventLog events={state.events} />
            </div>
          </>
        )}
      </main>
    </>
  )
}

export default App
