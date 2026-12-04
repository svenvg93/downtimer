// Package monitor pings a target continuously, detects outages and records
// them in a CSV file and an event log.
package monitor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Pinger sends one ping and returns the round-trip time.
type Pinger interface {
	Ping(ip net.IP, timeout time.Duration) (time.Duration, error)
}

// Config holds the settings that can be changed from the dashboard.
type Config struct {
	Target        string `json:"target"`
	IntervalMs    int    `json:"intervalMs"`
	TimeoutMs     int    `json:"timeoutMs"`
	FailThreshold int    `json:"failThreshold"`
}

// Validate reports whether the settings are in range.
func (c Config) Validate() error {
	switch {
	case c.Target == "":
		return errors.New("target is empty")
	case c.IntervalMs < 100 || c.IntervalMs > 60000:
		return errors.New("interval must be between 100 and 60000 ms")
	case c.TimeoutMs < 100 || c.TimeoutMs > 10000:
		return errors.New("timeout must be between 100 and 10000 ms")
	case c.FailThreshold < 1 || c.FailThreshold > 100:
		return errors.New("fail threshold must be between 1 and 100")
	}
	return nil
}

// Sample is one ping result.
type Sample struct {
	T   int64   `json:"t"`             // unix ms
	RTT float64 `json:"rtt"`           // ms, -1 when the ping failed
	Err string  `json:"err,omitempty"` // failure reason
}

// Outage is a period in which the target did not answer.
type Outage struct {
	ID     int
	Target string
	Start  time.Time
	End    time.Time // zero while ongoing
	Missed int
	Reason string
	Note   string

	IPBefore  string // external IP when the outage started (last known)
	IPAfter   string // external IP after the connection came back
	IPPending bool   // ended, waiting for the IP check before it is written to the CSV
}

// Duration returns how long the outage lasted, or has lasted until now.
func (o *Outage) Duration(now time.Time) time.Duration {
	if o.End.IsZero() {
		return now.Sub(o.Start)
	}
	return o.End.Sub(o.Start)
}

// Event is one line of the event log.
type Event struct {
	T     time.Time
	Level string // info, down, up
	Msg   string
}

const (
	maxSamples = 7200
	maxEvents  = 2000
	timeLayout = "2006-01-02 15:04:05.000"
)

// Monitor pings a target, detects outages and saves them to CSV.
type Monitor struct {
	mu      sync.Mutex
	cfg     Config
	p       Pinger
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}

	csvPath string
	logPath string
	logFile *os.File
	console io.Writer
	logErr  bool // writing the event log failed; warned once

	trackIP   bool      // the external IP check is on
	onRecover func()    // called (without the lock) when an outage ends
	extIP     string    // last known external IP
	pendingIP []*Outage // ended outages waiting for an external IP check

	samples []Sample
	history []bucket // one per minute, for long chart windows
	outages []*Outage
	events  []Event
	current *Outage

	sent, lost       int
	rttSum           float64
	rttMin, rttMax   float64
	rttCount         int
	lastRTT          float64
	lastErr          string
	lastAt           time.Time
	failStreak       int
	firstFail        time.Time
	firstFailErr     string
	monitorStart     time.Time
	monitoredBefore  time.Duration // monitoring time of earlier start/stop periods for this target
	totalDownClosed  time.Duration
	outagesForTarget int
}

// Options are the settings of a Monitor that cannot change while it runs.
type Options struct {
	LogDir  string    // folder for the outage CSV and the event log
	Console io.Writer // also receives every event; nil means none

	// TrackIP records the external IP before and after each outage. The IP
	// comes from IPChecked, so call it after every external IP check.
	TrackIP bool
	// OnRecover is called when an outage ends, for example to check the
	// external IP right away. It is called without the Monitor's lock held.
	OnRecover func()
}

// New returns a stopped Monitor. Call Close when done with it.
func New(cfg Config, p Pinger, opts Options) (*Monitor, error) {
	if err := os.MkdirAll(opts.LogDir, 0o755); err != nil {
		return nil, err
	}
	stamp := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(opts.LogDir, "events_"+stamp+".log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	console := opts.Console
	if console == nil {
		console = io.Discard
	}
	return &Monitor{
		cfg:       cfg,
		p:         p,
		csvPath:   filepath.Join(opts.LogDir, "outages_"+stamp+".csv"),
		logPath:   logPath,
		logFile:   f,
		console:   console,
		trackIP:   opts.TrackIP,
		onRecover: opts.OnRecover,
	}, nil
}

// Close closes the event log. Stop the monitor first.
func (m *Monitor) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.logFile.Close()
}

// CSVPath returns the file outages are saved to.
func (m *Monitor) CSVPath() string { return m.csvPath }

// LogPath returns the file events are written to.
func (m *Monitor) LogPath() string { return m.logPath }

// ---------- control ----------

// Start starts pinging. It does nothing when the monitor is already running.
func (m *Monitor) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return
	}
	m.running = true
	m.monitorStart = time.Now()
	m.failStreak = 0
	m.stopCh = make(chan struct{})
	m.doneCh = make(chan struct{})
	m.addEvent("info", fmt.Sprintf("Monitoring started: %s (every %d ms, timeout %d ms, outage after %d timeout(s))",
		m.cfg.Target, m.cfg.IntervalMs, m.cfg.TimeoutMs, m.cfg.FailThreshold))
	go m.loop(m.cfg, m.stopCh, m.doneCh)
}

// Stop stops pinging. An outage that is still going on is closed with the given note.
func (m *Monitor) Stop(note string) {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	stop, done := m.stopCh, m.doneCh
	m.mu.Unlock()

	close(stop)
	<-done

	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if m.current != nil {
		d := m.current.Duration(now)
		m.closeOutage(now, note, false)
		m.addEvent("up", fmt.Sprintf("Outage closed at stop - down for %s", fmtDur(d)))
	}
	m.flushPendingIP() // don't leave outages unsaved while waiting for an IP check
	m.monitoredBefore += now.Sub(m.monitorStart)
	m.running = false
	m.addEvent("info", fmt.Sprintf("Monitoring stopped. Sent %d, lost %d, outages %d, total downtime %s",
		m.sent, m.lost, m.outagesForTarget, fmtDur(m.totalDownClosed)))
}

// Reconfigure applies new settings. Statistics restart when the target changes.
func (m *Monitor) Reconfigure(cfg Config) {
	m.Stop("Settings changed while down")
	m.mu.Lock()
	if cfg.Target != m.cfg.Target {
		m.samples, m.history = nil, nil
		m.sent, m.lost, m.rttSum, m.rttCount = 0, 0, 0, 0
		m.rttMin, m.rttMax, m.lastRTT, m.lastErr = 0, 0, 0, ""
		m.lastAt = time.Time{}
		m.monitoredBefore, m.totalDownClosed, m.outagesForTarget = 0, 0, 0
	}
	m.cfg = cfg
	m.mu.Unlock()
	m.Start()
}

// ---------- ping loop ----------

func (m *Monitor) loop(cfg Config, stop, done chan struct{}) {
	defer close(done)
	interval := time.Duration(cfg.IntervalMs) * time.Millisecond
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	for {
		start := time.Now()
		rtt, err := m.pingOnce(cfg.Target, timeout)
		select {
		case <-stop:
			return
		default:
		}
		if m.record(cfg, start, rtt, err) && m.onRecover != nil {
			m.onRecover()
		}

		wait := interval - time.Since(start)
		if wait < 0 {
			wait = 0
		}
		select {
		case <-stop:
			return
		case <-time.After(wait):
		}
	}
}

func (m *Monitor) pingOnce(target string, timeout time.Duration) (time.Duration, error) {
	ip := net.ParseIP(target)
	if ip == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", target)
		cancel()
		if err != nil || len(ips) == 0 {
			return 0, fmt.Errorf("DNS lookup failed for %s", target)
		}
		ip = ips[0]
	}
	return m.p.Ping(ip, timeout)
}

// record stores one ping result. It reports whether an outage ended.
func (m *Monitor) record(cfg Config, at time.Time, rtt time.Duration, err error) (recovered bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	m.sent++
	m.lastAt = now

	if err == nil {
		ms := float64(rtt.Microseconds()) / 1000
		m.addSample(Sample{T: at.UnixMilli(), RTT: ms})
		m.lastRTT, m.lastErr = ms, ""
		m.rttSum += ms
		m.rttCount++
		if m.rttCount == 1 || ms < m.rttMin {
			m.rttMin = ms
		}
		if ms > m.rttMax {
			m.rttMax = ms
		}
		if m.current != nil {
			d := m.current.Duration(now)
			missed := m.current.Missed
			m.closeOutage(now, "", true)
			m.addEvent("up", fmt.Sprintf("OUTAGE ENDED - %s was down for %s (%d missed pings)", cfg.Target, fmtDur(d), missed))
			recovered = true
		}
		m.failStreak = 0
		return recovered
	}

	reason := sentence(err.Error())
	m.lost++
	m.lastErr = reason
	m.addSample(Sample{T: at.UnixMilli(), RTT: -1, Err: reason})
	m.failStreak++
	if m.failStreak == 1 {
		m.firstFail, m.firstFailErr = at, reason
	}
	if m.current != nil {
		m.current.Missed = m.failStreak
		return false
	}
	if m.failStreak >= cfg.FailThreshold {
		m.outagesForTarget++
		m.current = &Outage{
			ID:     len(m.outages) + 1,
			Target: cfg.Target,
			Start:  m.firstFail,
			Missed: m.failStreak,
			Reason: m.firstFailErr,
		}
		if m.trackIP {
			m.current.IPBefore = m.extIP
		}
		m.outages = append(m.outages, m.current)
		m.addEvent("down", fmt.Sprintf("OUTAGE STARTED - %s not reachable since %s (%s)",
			cfg.Target, m.firstFail.Format("15:04:05.000"), m.firstFailErr))
	}
	return false
}

// sentence returns s with its first letter in upper case. Go error strings
// start in lower case; the dashboard and the CSV show them as sentences.
func sentence(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// ---------- bookkeeping (call with m.mu held) ----------

func (m *Monitor) addSample(s Sample) {
	m.addToHistory(s)
	m.samples = append(m.samples, s)
	if len(m.samples) > maxSamples {
		m.samples = append([]Sample(nil), m.samples[len(m.samples)-maxSamples:]...)
	}
}

// Event adds an entry to the event log (for use from outside the monitor).
func (m *Monitor) Event(level, msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addEvent(level, msg)
}

func (m *Monitor) addEvent(level, msg string) {
	e := Event{T: time.Now(), Level: level, Msg: msg}
	m.events = append(m.events, e)
	if len(m.events) > maxEvents {
		m.events = m.events[len(m.events)-maxEvents:]
	}
	line := e.T.Format(timeLayout) + "  " + msg
	_, _ = fmt.Fprintln(m.console, line) // console output is best effort
	if _, err := fmt.Fprintln(m.logFile, line); err != nil && !m.logErr {
		m.logErr = true
		m.warn("could not write to the event log: %v", err)
	}
}

// warn prints a problem with the log files on the console.
func (m *Monitor) warn(format string, args ...any) {
	_, _ = fmt.Fprintf(m.console, "WARNING: "+format+"\n", args...)
}

// closeOutage ends the current outage. With waitForIP (and the IP check on) the CSV row
// is written once the next external IP check is done, so it can include the IP after.
func (m *Monitor) closeOutage(end time.Time, note string, waitForIP bool) {
	o := m.current
	o.End = end
	o.Note = note
	m.totalDownClosed += o.Duration(end)
	m.current = nil
	if waitForIP && m.trackIP {
		o.IPPending = true
		m.pendingIP = append(m.pendingIP, o)
		return
	}
	if m.trackIP {
		o.IPAfter = m.extIP
	}
	m.saveOutage(o)
}

func (m *Monitor) saveOutage(o *Outage) {
	if err := m.appendCSV(o); err != nil {
		m.warn("could not write outage to CSV: %v", err)
	}
}

// IPChecked is called by the IP checker after every check. It updates the
// known external IP, and outages that ended before the check started get its
// result as their "IP after" and are saved.
func (m *Monitor) IPChecked(started time.Time, ip string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ok {
		m.extIP = ip
	}
	keep := m.pendingIP[:0]
	for _, o := range m.pendingIP {
		if o.End.After(started) {
			keep = append(keep, o) // ended during this check: wait for the next one
			continue
		}
		o.IPPending = false
		if ok {
			o.IPAfter = ip
		}
		m.saveOutage(o)
	}
	m.pendingIP = keep
}

// flushPendingIP saves waiting outages with the last known IP (call with m.mu held).
func (m *Monitor) flushPendingIP() {
	for _, o := range m.pendingIP {
		o.IPPending = false
		o.IPAfter = m.extIP
		m.saveOutage(o)
	}
	m.pendingIP = nil
}

func fmtDur(d time.Duration) string {
	switch {
	case d >= time.Hour:
		return fmt.Sprintf("%dh %dm %ds", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
	case d >= time.Minute:
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	default:
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
}
