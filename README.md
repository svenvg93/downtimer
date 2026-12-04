# Downtimer

Downtimer pings a host continuously and records every outage: when the
connection went down, when it came back, and how long it was down. It also
tracks the external (public) IP address and logs every time it changes.

It is a single Windows exe with a live dashboard in the browser. It needs no
installation and no administrator rights.

- **Outages** are saved to `logs/outages_<date>.csv`, which opens in Excel. Each
  row has the start, end, duration, missed pings and external IP before and after.
- **Everything that happens** is also written to `logs/events_<date>.log`.
- **The dashboard** shows the status, latency chart, packet loss, the outage
  table and external IP changes.

See [HOW-TO-RUN.txt](HOW-TO-RUN.txt) for how to use it and the command-line options.

## Build

The app is Go (standard library only). The dashboard in `web/` is React with
[shadcn/ui](https://ui.shadcn.com), built with Vite into `internal/server/dist`
and embedded in the exe. Building it needs Node 24 and pnpm. From the repository root:

```sh
make web     # build the dashboard (run again after changing web/)
make dev     # build the dashboard and run from source, dashboard at http://localhost:8787
make web-dev # dashboard with hot reload at http://localhost:5173 (with make dev running)
make test    # run the tests (with the race detector)
make check   # vet, lint and test, the same as CI
make help    # all targets
```

Without `make web` the exe still builds and works, but the dashboard page only says
that it was not built. To build the Windows exe by hand:

```powershell
make web
$env:GOOS='windows'; $env:GOARCH='amd64'; go build -trimpath -ldflags "-s -w" -o downtimer.exe .
```

## Releasing

Releases are built automatically by [GoReleaser](https://goreleaser.com) in
GitHub Actions (`.github/workflows/release.yml`, config in `.goreleaser.yaml`).

1. On GitHub go to **Releases → Draft a new release**.
2. Create a new tag such as `v1.0.0`, write the release notes and click **Publish release**.
3. The workflow runs the tests and builds the exe, with the version built in. It then
   attaches `downtimer_<version>_windows_amd64.zip` (and `arm64`) plus `checksums.txt`
   to that release.

The exe itself is never committed. To try the release build locally without
uploading anything, run `goreleaser release --snapshot --clean`, which writes to `dist/`.

## Source files

| Path | What it does |
|---|---|
| `main.go` | Command-line options, wiring, startup and shutdown |
| `platform.go` | Default log folder, opening the browser, showing a fatal error |
| `internal/monitor/` | Ping loop, outage detection, CSV and event log, dashboard state |
| `internal/ipcheck/` | External IP lookup and change tracking |
| `internal/ping/` | Ping through the Windows ICMP API (no admin rights needed), or the system `ping` on macOS/Linux |
| `internal/server/` | Dashboard web server and API (localhost only); embeds the built dashboard from `dist/` |
| `web/` | The dashboard: React + shadcn/ui (`src/components/`), API types in `src/lib/api.ts` |
