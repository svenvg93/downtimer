package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type pinger interface {
	Ping(ip net.IP, timeout time.Duration) (time.Duration, error)
	Close()
}

type Config struct {
	Target        string `json:"target"`
	IntervalMs    int    `json:"intervalMs"`
	TimeoutMs     int    `json:"timeoutMs"`
	FailThreshold int    `json:"failThreshold"`
}

func (c Config) Validate() error {
	switch {
	case c.Target == "":
		return fmt.Errorf("target is empty")
	case c.IntervalMs < 100 || c.IntervalMs > 60000:
		return fmt.Errorf("interval must be between 100 and 60000 ms")
	case c.TimeoutMs < 100 || c.TimeoutMs > 10000:
		return fmt.Errorf("timeout must be between 100 and 10000 ms")
	case c.FailThreshold < 1 || c.FailThreshold > 100:
		return fmt.Errorf("fail threshold must be between 1 and 100")
	}
	return nil
}

type Sample struct {
	T   int64   `json:"t"`             // unix ms
	RTT float64 `json:"rtt"`           // ms, -1 when the ping failed
	Err string  `json:"err,omitempty"` // failure reason
}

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

func (o *Outage) Duration(now time.Time) time.Duration {
	if o.End.IsZero() {
		return now.Sub(o.Start)
	}
	return o.End.Sub(o.Start)
}

type Event struct {
	T     time.Time
	Level string // info, down, up
	Msg   string
}

const (
	maxSamples = 7200
	maxEvents  = 500
	timeLayout = "2006-01-02 15:04:05.000"
)

type Monitor struct {
	mu      sync.Mutex
	cfg     Config
	p       pinger
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}

	csvPath string
	logPath string

	samples []Sample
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

	// OnRecover is called (with the lock held, so it must not block) when an outage ends.
	OnRecover func()
	// ExternalIP returns the last known external IP and whether the IP check is on.
	// Called with the lock held; it must not call back into the Monitor.
	ExternalIP func() (ip string, enabled bool)

	pendingIP []*Outage // ended outages waiting for an external IP check
}

func NewMonitor(cfg Config, p pinger, logDir string) (*Monitor, error) {
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, err
	}
	stamp := time.Now().Format("2006-01-02_15-04-05")
	return &Monitor{
		cfg:     cfg,
		p:       p,
		csvPath: filepath.Join(logDir, "outages_"+stamp+".csv"),
		logPath: filepath.Join(logDir, "events_"+stamp+".log"),
	}, nil
}

// ---------- control ----------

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
		m.samples = nil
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
		m.record(cfg, start, rtt, err)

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

func (m *Monitor) record(cfg Config, at time.Time, rtt time.Duration, err error) {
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
			if m.OnRecover != nil {
				m.OnRecover()
			}
		}
		m.failStreak = 0
		return
	}

	m.lost++
	m.lastErr = err.Error()
	m.addSample(Sample{T: at.UnixMilli(), RTT: -1, Err: err.Error()})
	m.failStreak++
	if m.failStreak == 1 {
		m.firstFail, m.firstFailErr = at, err.Error()
	}
	if m.current != nil {
		m.current.Missed = m.failStreak
		return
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
		if ip, on := m.externalIP(); on {
			m.current.IPBefore = ip
		}
		m.outages = append(m.outages, m.current)
		m.addEvent("down", fmt.Sprintf("OUTAGE STARTED - %s not reachable since %s (%s)",
			cfg.Target, m.firstFail.Format("15:04:05.000"), m.firstFailErr))
	}
}

// ---------- bookkeeping (call with m.mu held) ----------

func (m *Monitor) addSample(s Sample) {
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
	fmt.Println(line)
	if f, err := os.OpenFile(m.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, line)
		f.Close()
	}
}

func (m *Monitor) externalIP() (string, bool) {
	if m.ExternalIP == nil {
		return "", false
	}
	return m.ExternalIP()
}

// closeOutage ends the current outage. With waitForIP (and the IP check on) the CSV row
// is written once the next external IP check is done, so it can include the IP after.
func (m *Monitor) closeOutage(end time.Time, note string, waitForIP bool) {
	o := m.current
	o.End = end
	o.Note = note
	m.totalDownClosed += o.Duration(end)
	m.current = nil
	ip, on := m.externalIP()
	if waitForIP && on {
		o.IPPending = true
		m.pendingIP = append(m.pendingIP, o)
		return
	}
	if on {
		o.IPAfter = ip
	}
	m.saveOutage(o)
}

func (m *Monitor) saveOutage(o *Outage) {
	if err := m.appendCSV(o); err != nil {
		fmt.Println("WARNING: could not write outage to CSV:", err)
	}
}

// IPChecked is called by the IP checker after every check. Outages that ended
// before the check started get its result as their "IP after" and are saved.
func (m *Monitor) IPChecked(started time.Time, ip string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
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
	ip, _ := m.externalIP()
	for _, o := range m.pendingIP {
		o.IPPending = false
		o.IPAfter = ip
		m.saveOutage(o)
	}
	m.pendingIP = nil
}

var csvHeader = []string{"#", "Target", "OutageStart", "OutageEnd", "DurationSeconds", "Duration", "MissedPings", "Reason", "Note",
	"ExternalIPBefore", "ExternalIPAfter", "ExternalIPChanged"}

func outageRow(o *Outage, now time.Time) []string {
	end := "ongoing"
	if !o.End.IsZero() {
		end = o.End.Format(timeLayout)
	}
	after := o.IPAfter
	if o.IPPending {
		after = "checking"
	}
	d := o.Duration(now)
	return []string{
		strconv.Itoa(o.ID), o.Target, o.Start.Format(timeLayout), end,
		strconv.FormatFloat(d.Seconds(), 'f', 1, 64), fmtDur(d),
		strconv.Itoa(o.Missed), o.Reason, o.Note,
		o.IPBefore, after, ipChanged(o),
	}
}

// ipChanged is "yes" or "no" when both IPs are known, otherwise empty.
func ipChanged(o *Outage) string {
	if o.IPBefore == "" || o.IPAfter == "" || o.IPPending {
		return ""
	}
	if o.IPBefore != o.IPAfter {
		return "yes"
	}
	return "no"
}

func newCSVWriter(w io.Writer) *csv.Writer {
	cw := csv.NewWriter(w)
	cw.Comma = ';' // Excel with Dutch/European settings splits on ;
	return cw
}

func (m *Monitor) appendCSV(o *Outage) error {
	_, statErr := os.Stat(m.csvPath)
	f, err := os.OpenFile(m.csvPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	w := newCSVWriter(f)
	if os.IsNotExist(statErr) {
		w.Write(csvHeader)
	}
	w.Write(outageRow(o, time.Now()))
	w.Flush()
	return w.Error()
}

// WriteAllCSV writes every outage of this session (including an ongoing one).
func (m *Monitor) WriteAllCSV(w io.Writer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	cw := newCSVWriter(w)
	cw.Write(csvHeader)
	for _, o := range m.outages {
		cw.Write(outageRow(o, now))
	}
	cw.Flush()
	return cw.Error()
}

// ---------- state for the dashboard ----------

type OutageJSON struct {
	ID          int     `json:"id"`
	Target      string  `json:"target"`
	Start       int64   `json:"start"`
	End         int64   `json:"end,omitempty"`
	Ongoing     bool    `json:"ongoing"`
	DurationSec float64 `json:"durationSec"`
	Missed      int     `json:"missed"`
	Reason      string  `json:"reason"`
	Note        string  `json:"note,omitempty"`
	IPBefore    string  `json:"ipBefore"`
	IPAfter     string  `json:"ipAfter"`
	IPPending   bool    `json:"ipPending"`
	IPChanged   string  `json:"ipChanged"`
}

type EventJSON struct {
	T     int64  `json:"t"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

type State struct {
	Now           int64        `json:"now"`
	Running       bool         `json:"running"`
	Config        Config       `json:"config"`
	Status        string       `json:"status"` // up, down, stopped, waiting
	LastRTT       float64      `json:"lastRtt"`
	LastErr       string       `json:"lastErr"`
	Sent          int          `json:"sent"`
	Lost          int          `json:"lost"`
	LossPct       float64      `json:"lossPct"`
	MinRTT        float64      `json:"minRtt"`
	AvgRTT        float64      `json:"avgRtt"`
	MaxRTT        float64      `json:"maxRtt"`
	OutageCount   int          `json:"outageCount"`
	TotalDownSec  float64      `json:"totalDownSec"`
	MonitoringSec float64      `json:"monitoringSec"`
	Current       *OutageJSON  `json:"current"`
	Samples       []Sample     `json:"samples"`
	Outages       []OutageJSON `json:"outages"`
	Events        []EventJSON  `json:"events"`
	Version       string       `json:"version"`
	CSVPath       string       `json:"csvPath"`
	LogPath       string       `json:"logPath"`
	ExternalIP    IPState      `json:"externalIp"`
}

func toOutageJSON(o *Outage, now time.Time) OutageJSON {
	j := OutageJSON{
		ID: o.ID, Target: o.Target, Start: o.Start.UnixMilli(), Ongoing: o.End.IsZero(),
		DurationSec: o.Duration(now).Seconds(), Missed: o.Missed, Reason: o.Reason, Note: o.Note,
		IPBefore: o.IPBefore, IPAfter: o.IPAfter, IPPending: o.IPPending, IPChanged: ipChanged(o),
	}
	if !o.End.IsZero() {
		j.End = o.End.UnixMilli()
	}
	return j
}

func (m *Monitor) State(window time.Duration) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()

	s := State{
		Now: now.UnixMilli(), Running: m.running, Config: m.cfg,
		LastRTT: m.lastRTT, LastErr: m.lastErr, Sent: m.sent, Lost: m.lost,
		MinRTT: m.rttMin, MaxRTT: m.rttMax, OutageCount: m.outagesForTarget,
		CSVPath: m.csvPath, LogPath: m.logPath,
	}
	switch {
	case !m.running:
		s.Status = "stopped"
	case m.current != nil:
		s.Status = "down"
	case m.sent == 0:
		s.Status = "waiting"
	case m.lastErr != "":
		s.Status = "unstable" // timeouts, but fewer than the outage threshold
	default:
		s.Status = "up"
	}
	if m.sent > 0 {
		s.LossPct = 100 * float64(m.lost) / float64(m.sent)
	}
	if m.rttCount > 0 {
		s.AvgRTT = m.rttSum / float64(m.rttCount)
	}
	down := m.totalDownClosed
	if m.current != nil {
		c := toOutageJSON(m.current, now)
		s.Current = &c
		down += m.current.Duration(now)
	}
	s.TotalDownSec = down.Seconds()
	mon := m.monitoredBefore
	if m.running {
		mon += now.Sub(m.monitorStart)
	}
	s.MonitoringSec = mon.Seconds()

	from := now.Add(-window).UnixMilli()
	s.Samples = []Sample{}
	for _, smp := range m.samples {
		if smp.T >= from {
			s.Samples = append(s.Samples, smp)
		}
	}
	s.Outages = []OutageJSON{}
	for i := len(m.outages) - 1; i >= 0; i-- {
		s.Outages = append(s.Outages, toOutageJSON(m.outages[i], now))
	}
	s.Events = []EventJSON{}
	for i := len(m.events) - 1; i >= 0 && len(s.Events) < 100; i-- {
		e := m.events[i]
		s.Events = append(s.Events, EventJSON{T: e.T.UnixMilli(), Level: e.Level, Msg: e.Msg})
	}
	return s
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
