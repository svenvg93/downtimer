import { useState } from "react"
import { PowerIcon } from "lucide-react"

import { cn } from "@/lib/utils"
import { post, type State, type Status } from "@/lib/api"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ThemeToggle } from "@/components/theme-toggle"

const labels: Record<Status, string> = {
  up: "Online",
  down: "DOWN",
  stopped: "Stopped",
  waiting: "Starting…",
  unstable: "Online – packet lost",
}

const dotColor: Record<Status | "offline", string> = {
  up: "bg-success",
  down: "bg-destructive animate-pulse",
  unstable: "bg-warning",
  stopped: "bg-muted-foreground",
  waiting: "bg-muted-foreground",
  offline: "bg-muted-foreground",
}

export function AppHeader({
  state,
  offline,
  onChange,
}: {
  state: State | null
  offline: boolean
  onChange: () => void
}) {
  const [quitOpen, setQuitOpen] = useState(false)
  const status = offline ? "offline" : (state?.status ?? "waiting")
  const label = offline
    ? "App closed"
    : state
      ? labels[state.status]
      : "Connecting…"

  const quit = async () => {
    setQuitOpen(false)
    await post("/api/quit").catch(() => {})
    onChange()
  }

  return (
    <header className="sticky top-0 z-10 flex flex-wrap items-center gap-x-4 gap-y-2 border-b bg-card px-6 py-3">
      <h1 className="font-heading text-xl font-semibold">
        Downtimer{" "}
        <span className="text-sm font-normal text-muted-foreground">
          {state?.version}
        </span>
      </h1>
      <Badge variant="outline" className="h-7 gap-2 px-3 text-sm">
        <span className={cn("size-2.5 rounded-full", dotColor[status])} />
        {label}
      </Badge>
      <div className="ml-auto flex gap-2">
        <ThemeToggle />
        <AlertDialog open={quitOpen} onOpenChange={setQuitOpen}>
          <AlertDialogTrigger
            render={
              <Button
                variant="outline"
                disabled={offline}
                title="Stop monitoring and close the app"
              />
            }
          >
            <PowerIcon data-icon="inline-start" />
            Quit app
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Close Downtimer?</AlertDialogTitle>
              <AlertDialogDescription>
                This stops monitoring and closes the app. The event log with
                everything so far stays in the logs folder.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>Cancel</AlertDialogCancel>
              <AlertDialogAction variant="destructive" onClick={quit}>
                Quit app
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>
    </header>
  )
}
