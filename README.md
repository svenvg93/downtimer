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

Go, standard library only. From the repository root:

```sh
make dev     # run from source, dashboard at http://localhost:8787
make test    # run the tests
make help    # all targets
```

To build the Windows exe by hand:

```powershell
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

| File | What it does |
|---|---|
| `main.go` | Command-line options, local web server (localhost only), startup |
| `monitor.go` | Ping loop, outage detection, CSV and event log |
| `ipcheck.go` | External IP lookup and change tracking |
| `ping_windows.go` | Ping through the Windows ICMP API (no admin rights needed) |
| `ping_other.go` | Fallback for macOS/Linux using the system `ping` |
| `web/index.html` | Dashboard, embedded in the exe |
