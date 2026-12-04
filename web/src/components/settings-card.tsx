import { useState, type FormEvent } from "react"
import { PlayIcon, SquareIcon } from "lucide-react"

import { post, type Config } from "@/lib/api"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"

type Form = Record<keyof Config, string>

const toForm = (c: Config): Form => ({
  target: c.target,
  intervalMs: String(c.intervalMs),
  timeoutMs: String(c.timeoutMs),
  failThreshold: String(c.failThreshold),
})

// SettingsCard edits the ping settings and starts or stops monitoring. The
// fields are filled from the app once, so polling never overwrites what the
// user is typing. running is undefined while the app is not reachable.
export function SettingsCard({
  config,
  running,
  onChange,
}: {
  config: Config | undefined
  running: boolean | undefined
  onChange: () => void
}) {
  const [form, setForm] = useState<Form | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)

  if (config && !loaded) {
    setForm(toForm(config))
    setLoaded(true)
  }

  const set = (k: keyof Config) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => (f ? { ...f, [k]: e.target.value } : f))

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!form) return
    setError("")
    setBusy(true)
    try {
      const cfg: Config = {
        target: form.target.trim(),
        intervalMs: Number(form.intervalMs),
        timeoutMs: Number(form.timeoutMs),
        failThreshold: Number(form.failThreshold),
      }
      await post("/api/config", cfg)
      // The app now runs with exactly these settings; show them as it does.
      setForm(toForm(cfg))
      onChange()
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setBusy(false)
    }
  }

  const toggle = async () => {
    await post(running ? "/api/stop" : "/api/start").catch(() => {})
    onChange()
  }

  const num = (
    k: Exclude<keyof Config, "target">,
    label: string,
    attrs: { min: number; max: number; step?: number }
  ) => (
    <Field className="w-44" data-invalid={!!error || undefined}>
      <FieldLabel htmlFor={"f-" + k}>{label}</FieldLabel>
      <Input
        id={"f-" + k}
        type="number"
        required
        {...attrs}
        value={form?.[k] ?? ""}
        onChange={set(k)}
        aria-invalid={!!error || undefined}
      />
    </Field>
  )

  return (
    <Card>
      <CardHeader>
        <CardTitle>Settings</CardTitle>
        <CardDescription>
          Tip: ping your router/gateway to check the local network, and a public
          address like 8.8.8.8 or 1.1.1.1 to check the internet connection.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={submit} className="flex flex-col gap-3">
          <FieldGroup className="flex-row flex-wrap items-end gap-3">
            <Field className="w-60" data-invalid={!!error || undefined}>
              <FieldLabel htmlFor="f-target">Host or IP</FieldLabel>
              <Input
                id="f-target"
                required
                value={form?.target ?? ""}
                onChange={set("target")}
                aria-invalid={!!error || undefined}
              />
            </Field>
            {num("intervalMs", "Interval (ms)", {
              min: 100,
              max: 60000,
              step: 100,
            })}
            {num("timeoutMs", "Timeout (ms)", {
              min: 100,
              max: 10000,
              step: 100,
            })}
            {num("failThreshold", "Outage after N timeouts", {
              min: 1,
              max: 100,
            })}
            <Button type="submit" disabled={!form || busy}>
              Apply &amp; restart
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={toggle}
              disabled={running === undefined}
            >
              {running ? (
                <SquareIcon data-icon="inline-start" />
              ) : (
                <PlayIcon data-icon="inline-start" />
              )}
              {running ? "Stop" : "Start"}
            </Button>
          </FieldGroup>
          <FieldError>{error}</FieldError>
        </form>
      </CardContent>
    </Card>
  )
}
