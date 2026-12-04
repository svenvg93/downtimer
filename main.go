// Downtimer pings a host continuously and records every outage. It serves a
// live dashboard on localhost.
package main

import (
	"context"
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

	"github.com/svenvg93/downtimer/internal/ipcheck"
	"github.com/svenvg93/downtimer/internal/monitor"
	"github.com/svenvg93/downtimer/internal/ping"
	"github.com/svenvg93/downtimer/internal/server"
)

// version is set at build time by GoReleaser (-X main.version=...).
var version = "dev"

func main() {
	cfg := monitor.Config{}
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
	p, err := ping.New()
	if err != nil {
		fatal(err)
	}
	defer p.Close()

	mon, err := monitor.New(cfg, p, *logDir)
	if err != nil {
		fatal(err)
	}

	if *ipEvery < 0 {
		*ipEvery = 0
	}
	if *ipEvery > 0 && *ipEvery < 10 {
		*ipEvery = 10 // be polite to the free IP services
	}
	ipc := ipcheck.New(time.Duration(*ipEvery)*time.Second, ipcheck.DefaultServices, "downtimer/"+version, mon.Event)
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
	srv := &http.Server{Handler: server.New(mon, ipc, version, quit)}
	go srv.Serve(ln)

	fmt.Println()
	fmt.Println("  Downtimer " + version)
	fmt.Println("  Dashboard : " + url)
	fmt.Println("  Outages   : " + mon.CSVPath())
	fmt.Println("  Events    : " + mon.LogPath())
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
