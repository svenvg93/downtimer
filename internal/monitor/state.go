package monitor

import "time"

// OutageJSON is an outage as the dashboard receives it.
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

// EventJSON is an event as the dashboard receives it.
type EventJSON struct {
	T     int64  `json:"t"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

// State is a snapshot of the monitor for the dashboard.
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
	Samples       []Sample     `json:"samples"` // raw pings, for windows up to rawWindowSec
	History       []Bucket     `json:"history"` // summaries, for longer windows
	Outages       []OutageJSON `json:"outages"`
	Events        []EventJSON  `json:"events"`
	LogPath       string       `json:"logPath"`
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

// State returns a snapshot with the pings of the last window (raw, or per period
// for long windows), newest outages and events first.
func (m *Monitor) State(window time.Duration) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()

	s := State{
		Now: now.UnixMilli(), Running: m.running, Config: m.cfg,
		LastRTT: m.lastRTT, LastErr: m.lastErr, Sent: m.sent, Lost: m.lost,
		MinRTT: m.rttMin, MaxRTT: m.rttMax, OutageCount: m.outagesForTarget,
		LogPath: m.logPath,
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
	s.History = []Bucket{}
	// Raw pings when they cover the window and are not too many to draw,
	// otherwise the per-minute history.
	raw := window <= rawWindowSec*time.Second &&
		window.Milliseconds()/int64(max(m.cfg.IntervalMs, 1)) <= maxSamples
	if !raw {
		s.History = historySince(m.history, from, window.Milliseconds())
	} else {
		for _, smp := range m.samples {
			if smp.T >= from {
				s.Samples = append(s.Samples, smp)
			}
		}
	}
	s.Outages = []OutageJSON{}
	for i := len(m.outages) - 1; i >= 0; i-- {
		s.Outages = append(s.Outages, toOutageJSON(m.outages[i], now))
	}
	s.Events = []EventJSON{}
	for i := len(m.events) - 1; i >= 0 && len(s.Events) < 500; i-- {
		e := m.events[i]
		s.Events = append(s.Events, EventJSON{T: e.T.UnixMilli(), Level: e.Level, Msg: e.Msg})
	}
	return s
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
