// Downtimer pings a host continuously and records every outage. It serves a
// live dashboard on localhost.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	if err := run(); err != nil {
		fatal(err)
	}
}

func run() error {
	cfg := monitor.Config{}
	flag.StringVar(&cfg.Target, "target", "8.8.8.8", "host or IP address to ping")
	flag.IntVar(&cfg.IntervalMs, "interval", 1000, "time between pings in ms")
	flag.IntVar(&cfg.TimeoutMs, "timeout", 1000, "wait this long (ms) for a reply before it counts as a timeout")
	flag.IntVar(&cfg.FailThreshold, "threshold", 1, "timeouts in a row before it counts as an outage")
	port := flag.Int("port", 8787, "port for the dashboard")
	lan := flag.Bool("lan", false, "also let other devices on your network open the dashboard (there is no login)")
	logDir := flag.String("logdir", defaultLogDir(), "folder for the event log")
	ipEvery := flag.Int("ipcheck", 60, "check the external IP address every N seconds (0 = off)")
	noBrowser := flag.Bool("no-browser", false, "do not open the dashboard in the browser")
	flag.Parse()

	if err := cfg.Validate(); err != nil {
		return err
	}
	if *ipEvery < 0 {
		*ipEvery = 0
	}
	if *ipEvery > 0 && *ipEvery < 10 {
		*ipEvery = 10 // be polite to the free IP services
	}

	p, err := ping.New()
	if err != nil {
		return err
	}
	defer p.Close()

	var ipc *ipcheck.Checker // set below; the monitor only calls it once it runs
	mon, err := monitor.New(cfg, p, monitor.Options{
		LogDir:    *logDir,
		Console:   os.Stdout,
		TrackIP:   *ipEvery > 0,
		OnRecover: func() { ipc.CheckSoon() }, // the IP may have changed during the outage
	})
	if err != nil {
		return err
	}
	defer func() { _ = mon.Close() }()

	ipc = ipcheck.New(time.Duration(*ipEvery)*time.Second, ipcheck.DefaultServices, "downtimer/"+version, mon.Event)
	ipc.OnChecked = mon.IPChecked

	host := "127.0.0.1" // this computer only
	if *lan {
		host = "" // every network interface
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(*port)))
	if err != nil {
		ln, err = net.Listen("tcp", net.JoinHostPort(host, "0")) // port in use: pick a free one
		if err != nil {
			return err
		}
	}
	listenPort := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://localhost:%d/", listenPort)

	quit := make(chan string, 1)
	srv := &http.Server{
		Handler:           server.New(mon, ipc, version, quit, *lan),
		ReadHeaderTimeout: 10 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	fmt.Println()
	fmt.Println("  Downtimer " + version)
	fmt.Println("  Dashboard : " + url)
	if *lan {
		for _, u := range networkURLs(listenPort) {
			fmt.Println("  Network   : " + u)
		}
		fmt.Println("  Other devices on your network can open the dashboard; it has no login.")
	}
	fmt.Println("  Events    : " + mon.LogPath())
	fmt.Println("  Close this window or press Ctrl+C to stop.")
	fmt.Println()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mon.Start()
	go ipc.Run(ctx)
	if !*noBrowser {
		openBrowser(url)
	}

	var runErr error
	select {
	case <-ctx.Done():
		mon.Stop("Still down when the app was closed")
	case note := <-quit:
		mon.Stop(note)
	case runErr = <-serveErr:
		mon.Stop("Still down when the dashboard server failed")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && runErr == nil {
		runErr = err
	}
	return runErr
}

// networkURLs returns the dashboard address for each IPv4 address this
// computer has on a network, for use from other devices with -lan.
func networkURLs(port int) []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var urls []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil || ip.IsLinkLocalUnicast() {
				continue // IPv6 and self-assigned addresses are rarely what you want to type
			}
			urls = append(urls, fmt.Sprintf("http://%s:%d/", ip, port))
		}
	}
	return urls
}
