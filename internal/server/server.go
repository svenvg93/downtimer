// Package server serves the dashboard and its JSON API on localhost.
package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/svenvg93/downtimer/internal/ipcheck"
	"github.com/svenvg93/downtimer/internal/monitor"
)

//go:embed web
var webFiles embed.FS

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
	static, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(static)))

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		window := 300 * time.Second
		if v, err := strconv.Atoi(r.URL.Query().Get("window")); err == nil && v > 0 && v <= 7200 {
			window = time.Duration(v) * time.Second
		}
		writeJSON(w, stateResponse{State: mon.State(window), ExternalIP: ipc.State(), Version: version})
	})

	mux.HandleFunc("/api/outages.csv", func(w http.ResponseWriter, r *http.Request) {
		name := "outages_" + time.Now().Format("2006-01-02_15-04") + ".csv"
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		mon.WriteAllCSV(w)
	})

	mux.HandleFunc("/api/config", post(func(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/ipcheck", post(func(w http.ResponseWriter, r *http.Request) {
		ipc.CheckSoon()
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/start", post(func(w http.ResponseWriter, r *http.Request) {
		mon.Start()
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/stop", post(func(w http.ResponseWriter, r *http.Request) {
		mon.Stop("Still down when monitoring was stopped")
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/quit", post(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		select {
		case quit <- "Still down when the app was closed":
		default:
		}
	}))

	return localOnly(mux)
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

// post only accepts POST requests carrying our custom header, so other websites
// open in the browser cannot control the monitor.
func post(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("X-Downtimer") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
