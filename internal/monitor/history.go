package monitor

import "math"

// The chart shows raw pings for windows up to rawWindowSec (if the last
// maxSamples pings cover it). Otherwise it uses the history: one summary per
// minute, kept for historyMinutes.
const (
	rawWindowSec   = 3600
	historyMinutes = 7 * 24 * 60
	historyPoints  = 720 // at most this many points per chart; longer windows merge minutes
	minuteMs       = 60_000
)

// Bucket summarises the pings of a period for the dashboard: the minimum,
// average and maximum reply time (0 when nothing replied) and how many pings
// were sent and lost. T is the start of the period (unix ms), Ms its length.
type Bucket struct {
	T    int64   `json:"t"`
	Ms   int64   `json:"ms"`
	Sent int     `json:"sent"`
	Lost int     `json:"lost"`
	Min  float64 `json:"min"`
	Avg  float64 `json:"avg"`
	Max  float64 `json:"max"`
}

// bucket is a period being summed up.
type bucket struct {
	t          int64 // start, unix ms
	sent, lost int
	sum        float64 // of the reply times
	min, max   float64
}

func (b *bucket) add(s Sample) {
	b.sent++
	if s.RTT < 0 {
		b.lost++
		return
	}
	if b.sent-b.lost == 1 {
		b.min, b.max = s.RTT, s.RTT
	} else {
		b.min, b.max = math.Min(b.min, s.RTT), math.Max(b.max, s.RTT)
	}
	b.sum += s.RTT
}

func (b *bucket) merge(o bucket) {
	switch {
	case o.sent == o.lost: // no replies: only the counts change
	case b.sent == b.lost:
		b.min, b.max = o.min, o.max
	default:
		b.min, b.max = math.Min(b.min, o.min), math.Max(b.max, o.max)
	}
	b.sent += o.sent
	b.lost += o.lost
	b.sum += o.sum
}

func (b bucket) toJSON(ms int64) Bucket {
	j := Bucket{T: b.t, Ms: ms, Sent: b.sent, Lost: b.lost, Min: b.min, Max: b.max}
	if n := b.sent - b.lost; n > 0 {
		j.Avg = b.sum / float64(n)
	}
	return j
}

// addToHistory counts a sample in the minute it belongs to (call with m.mu held).
func (m *Monitor) addToHistory(s Sample) {
	t := s.T - s.T%minuteMs
	if n := len(m.history); n == 0 || m.history[n-1].t != t {
		m.history = append(m.history, bucket{t: t})
		if len(m.history) > historyMinutes {
			m.history = append([]bucket(nil), m.history[len(m.history)-historyMinutes:]...)
		}
	}
	m.history[len(m.history)-1].add(s)
}

// historySince returns the minutes from 'from' (unix ms) on, merged into
// periods so that a window of windowMs gives at most historyPoints of them.
func historySince(minutes []bucket, from, windowMs int64) []Bucket {
	step := int64(math.Ceil(float64(windowMs)/float64(historyPoints*minuteMs))) * minuteMs
	if step < minuteMs {
		step = minuteMs
	}
	out := []Bucket{}
	var cur bucket
	have := false
	for _, b := range minutes {
		if b.t+minuteMs <= from {
			continue
		}
		t := b.t - b.t%step
		if have && cur.t != t {
			out = append(out, cur.toJSON(step))
			have = false
		}
		if !have {
			cur, have = bucket{t: t}, true
		}
		cur.merge(b)
	}
	if have {
		out = append(out, cur.toJSON(step))
	}
	return out
}
