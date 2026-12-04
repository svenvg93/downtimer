# Developing Downtimer

How Downtimer works is described for users in the [README](README.md). This
page is for building, changing and releasing it.

## Before you start

If you work on this project with an AI coding agent (Claude Code, Cursor, …),
install the project's agent skills first:

```sh
make skills
```

This installs the [shadcn/ui skill](https://github.com/shadcn-ui/ui/tree/main/skills/shadcn)
with the `skills` CLI (`npx skills`). It teaches the agent how to add and
compose shadcn components the way `web/` uses them. `make dev` runs it for you
the first time. The installed skills (`.agents/`, `.claude/skills/`) and
`skills-lock.json` are not committed.

## Build

The app is Go (standard library only). The dashboard in `web/` is React with
[shadcn/ui](https://ui.shadcn.com), built with Vite into `internal/server/dist`
and embedded in the app. Building it needs Go, Node 24 and pnpm. From the
repository root:

```sh
make dev     # run from source; the dashboard opens at http://localhost:5173 and
             # reloads on every change in web/ (restart for Go changes)
make run     # build the dashboard into the app and run it like a release, at http://localhost:8787
make web     # only build the dashboard into internal/server/dist
make test    # run the tests (with the race detector)
make check   # vet, lint and test, the same as CI
make help    # all targets
```

`make dev` and `make run` take the app's options in `ARGS`, for example
`make dev ARGS="-target 1.1.1.1 -interval 500"`, and the port in `PORT`.

Without `make web` the app still builds and works, but the dashboard page only
says that it was not built. To build the app by hand:

```sh
make web
go build -trimpath -ldflags "-s -w" -o downtimer .   # for this machine

# for another system, set GOOS (windows, darwin, linux) and GOARCH (amd64, arm64):
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o downtimer.exe .
```

## Releasing

Releases are built automatically by [GoReleaser](https://goreleaser.com) in
GitHub Actions (`.github/workflows/release.yml`, config in `.goreleaser.yaml`).

1. On GitHub go to **Releases → Draft a new release**.
2. Create a new tag such as `v1.0.0`, write the release notes and click **Publish release**.
3. The workflow runs the tests and builds the app for Windows, macOS and Linux
   (amd64 and arm64 each), with the version built in. It then attaches these
   archives plus `checksums.txt` to that release:
   - `downtimer_<version>_windows_<arch>.zip`
   - `downtimer_<version>_macos_<arch>.tar.gz`
   - `downtimer_<version>_linux_<arch>.tar.gz`

   Each archive holds the app and the README. The binaries are not signed, so
   the README explains how to get past SmartScreen and Gatekeeper.

Built binaries are never committed. To try the release build locally without
uploading anything, run `make snapshot`, which writes to `dist/`.

## Source files

| Path | What it does |
|---|---|
| `main.go` | Command-line options, wiring, startup and shutdown |
| `platform.go` | Default log folder, opening the browser, showing a fatal error |
| `internal/monitor/` | Ping loop, outage detection, event log, dashboard state and chart history |
| `internal/ipcheck/` | External IP lookup and change tracking |
| `internal/ping/` | Ping through the Windows ICMP API (no admin rights needed), or the system `ping` on macOS/Linux |
| `internal/server/` | Dashboard web server and API (localhost only); embeds the built dashboard from `dist/` |
| `web/` | The dashboard: React + shadcn/ui (`src/components/`), API types in `src/lib/api.ts` |
