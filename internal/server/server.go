// Package server serves the dashboard and its JSON API on localhost.
package server

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/svenvg93/downtimer/internal/ipcheck"
	"github.com/svenvg93/downtimer/internal/monitor"
)

// dist is the dashboard built from web/ (make web). In a checkout where it was
// not built it holds only .gitkeep, and the page says how to build it.
//
//go:embed all:dist
var distFiles embed.FS

const notBuiltPage = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Downtimer</title></head>
<body style="font-family:system-ui,sans-serif;margin:40px">
<h1>Dashboard not built</h1>
<p>This build of Downtimer has no dashboard. Run <code>make web</code> (needs Node and pnpm), then build again.</p>
<p>The API still works, for example <a href="/api/state">/api/state</a>.</p>
</body></html>
`

// stateResponse is what /api/state returns: the monitor state plus the
// external IP state and the app version.
type stateResponse struct {
	monitor.State
	ExternalIP ipcheck.State `json:"externalIp"`
	Version    string        `json:"version"`
}

// New returns the dashboard and its API. A message on quit asks the app to stop;
// the text is used as the note for an outage that is still going on.
func New(mon *monitor.Monitor, ipc *ipcheck.Checker, version string, quit chan<- string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", dashboard())

	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		window := 300 * time.Second
		if v, err := strconv.Atoi(r.URL.Query().Get("window")); err == nil && v > 0 && v <= 7*24*3600 {
			window = time.Duration(v) * time.Second
		}
		writeJSON(w, stateResponse{State: mon.State(window), ExternalIP: ipc.State(), Version: version})
	})

	mux.HandleFunc("GET /api/outages.csv", func(w http.ResponseWriter, _ *http.Request) {
		name := "outages_" + time.Now().Format("2006-01-02_15-04") + ".csv"
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		// An error here means the browser went away; the response has started, so there is nothing to report to.
		_ = mon.WriteAllCSV(w)
	})

	mux.HandleFunc("POST /api/config", fromDashboard(func(w http.ResponseWriter, r *http.Request) {
		var cfg monitor.Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		cfg.Target = strings.TrimSpace(cfg.Target)
		if err := cfg.Validate(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mon.Reconfigure(cfg)
		writeOK(w)
	}))
	mux.HandleFunc("POST /api/ipcheck", fromDashboard(func(w http.ResponseWriter, _ *http.Request) {
		ipc.CheckSoon()
		writeOK(w)
	}))
	mux.HandleFunc("POST /api/start", fromDashboard(func(w http.ResponseWriter, _ *http.Request) {
		mon.Start()
		writeOK(w)
	}))
	mux.HandleFunc("POST /api/stop", fromDashboard(func(w http.ResponseWriter, _ *http.Request) {
		mon.Stop("Still down when monitoring was stopped")
		writeOK(w)
	}))
	mux.HandleFunc("POST /api/quit", fromDashboard(func(w http.ResponseWriter, _ *http.Request) {
		writeOK(w)
		select {
		case quit <- "Still down when the app was closed":
		default:
		}
	}))

	return localOnly(mux)
}

// dashboard serves the built frontend, or a page that says it was not built.
func dashboard() http.Handler {
	static, err := fs.Sub(distFiles, "dist")
	if err != nil {
		panic(err) // "dist" is embedded at build time, so this cannot happen
	}
	if _, err := fs.Stat(static, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, notBuiltPage)
		})
	}
	return http.FileServer(http.FS(static))
}

// localOnly rejects requests whose Host header is not localhost (protects against DNS rebinding).
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// fromDashboard only accepts requests carrying our custom header. A browser
// only sends it from our own page, so other websites cannot control the monitor.
func fromDashboard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Downtimer") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func writeOK(w http.ResponseWriter) { writeJSON(w, map[string]bool{"ok": true}) }

func writeJSON(w http.ResponseWriter, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b) // a write error means the browser went away
}
