package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed web
var webFiles embed.FS

// version is set at build time by GoReleaser (-X main.version=...).
var version = "dev"

func main() {
	cfg := Config{}
	flag.StringVar(&cfg.Target, "target", "8.8.8.8", "host or IP address to ping")
	flag.IntVar(&cfg.IntervalMs, "interval", 1000, "time between pings in ms")
	flag.IntVar(&cfg.TimeoutMs, "timeout", 1000, "wait this long (ms) for a reply before it counts as a timeout")
	flag.IntVar(&cfg.FailThreshold, "threshold", 1, "timeouts in a row before it counts as an outage")
	port := flag.Int("port", 8787, "port for the dashboard (localhost only)")
	logDir := flag.String("logdir", defaultLogDir(), "folder for the outage CSV and event log")
	ipEvery := flag.Int("ipcheck", 60, "check the external IP address every N seconds (0 = off)")
	noBrowser := flag.Bool("no-browser", false, "do not open the dashboard in the browser")
	flag.Parse()

	if err := cfg.Validate(); err != nil {
		fatal(err)
	}
	p, err := newPinger()
	if err != nil {
		fatal(err)
	}
	defer p.Close()

	mon, err := NewMonitor(cfg, p, *logDir)
	if err != nil {
		fatal(err)
	}

	if *ipEvery < 0 {
		*ipEvery = 0
	}
	if *ipEvery > 0 && *ipEvery < 10 {
		*ipEvery = 10 // be polite to the free IP services
	}
	ipc := NewIPChecker(time.Duration(*ipEvery)*time.Second, defaultIPServices, mon.Event)
	mon.OnRecover = ipc.CheckSoon
	mon.ExternalIP = ipc.Current
	ipc.OnChecked = mon.IPChecked
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(*port))
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0") // port in use: pick a free one
		if err != nil {
			fatal(err)
		}
	}
	url := fmt.Sprintf("http://localhost:%d/", ln.Addr().(*net.TCPAddr).Port)

	quit := make(chan string, 1)
	srv := &http.Server{Handler: newHandler(mon, ipc, quit)}
	go srv.Serve(ln)

	fmt.Println()
	fmt.Println("  Downtimer " + version)
	fmt.Println("  Dashboard : " + url)
	fmt.Println("  Outages   : " + mon.csvPath)
	fmt.Println("  Events    : " + mon.logPath)
	fmt.Println("  Close this window or press Ctrl+C to stop.")
	fmt.Println()

	mon.Start()
	go ipc.Run(ctx)
	if !*noBrowser {
		openBrowser(url)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
		mon.Stop("Still down when the app was closed")
	case note := <-quit:
		mon.Stop(note)
	}
	srv.Close()
}

func newHandler(mon *Monitor, ipc *IPChecker, quit chan<- string) http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(static)))

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		window := 300 * time.Second
		if v, err := strconv.Atoi(r.URL.Query().Get("window")); err == nil && v > 0 && v <= 7200 {
			window = time.Duration(v) * time.Second
		}
		st := mon.State(window)
		st.ExternalIP = ipc.State()
		st.Version = version
		writeJSON(w, st)
	})

	mux.HandleFunc("/api/outages.csv", func(w http.ResponseWriter, r *http.Request) {
		name := "outages_" + time.Now().Format("2006-01-02_15-04") + ".csv"
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		mon.WriteAllCSV(w)
	})

	mux.HandleFunc("/api/config", post(func(w http.ResponseWriter, r *http.Request) {
		var cfg Config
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

func defaultLogDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "logs"
	}
	dir := filepath.Dir(exe)
	// "go run" builds into a temp folder: use the current folder instead.
	if strings.Contains(strings.ToLower(dir), strings.ToLower(os.TempDir())) {
		return "logs"
	}
	return filepath.Join(dir, "logs")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Open this address in your browser:", url)
	}
}

func fatal(err error) {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = fmt.Errorf("%s: %v", pe.Path, pe.Err)
	}
	fmt.Fprintln(os.Stderr, "Error:", err)
	fmt.Fprintln(os.Stderr, "Press Enter to close.")
	fmt.Scanln()
	os.Exit(1)
}
