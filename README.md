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

The source is in `src/` (Go, standard library only).

```powershell
cd src
go test ./...
$env:GOOS='windows'; $env:GOARCH='amd64'; go build -trimpath -ldflags "-s -w" -o ..\downtimer.exe .
```

| File | What it does |
|---|---|
| `src/main.go` | Command-line options, local web server (localhost only), startup |
| `src/monitor.go` | Ping loop, outage detection, CSV and event log |
| `src/ipcheck.go` | External IP lookup and change tracking |
| `src/ping_windows.go` | Ping through the Windows ICMP API (no admin rights needed) |
| `src/ping_other.go` | Fallback for macOS/Linux using the system `ping` |
| `src/web/index.html` | Dashboard, embedded in the exe |
