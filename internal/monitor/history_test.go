package monitor

import (
	"testing"
	"time"
)

func TestHistoryBucketsPerMinute(t *testing.T) {
	m := &Monitor{}
	base := int64(1_700_000_040_000) // a whole minute
	for i, rtt := range []float64{10, 20, -1, 30} {
		m.addSample(Sample{T: base + int64(i)*1000, RTT: rtt})
	}
	m.addSample(Sample{T: base + minuteMs, RTT: -1}) // next minute: only a timeout

	if len(m.history) != 2 {
		t.Fatalf("want 2 minutes, got %d", len(m.history))
	}
	got := historySince(m.history, 0, time.Hour.Milliseconds())
	want := []Bucket{
		{T: base, Ms: minuteMs, Sent: 4, Lost: 1, Min: 10, Avg: 20, Max: 30},
		{T: base + minuteMs, Ms: minuteMs, Sent: 1, Lost: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("bucket %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestHistoryMergesLongWindows(t *testing.T) {
	m := &Monitor{}
	base := int64(1_700_000_000_000)
	base -= base % (7 * 24 * minuteMs) // align, so merged periods line up
	for i := range 3 * 24 * 60 {       // three days, one ping per minute
		rtt := 10.0
		if i == 100 {
			rtt = 50
		}
		m.addSample(Sample{T: base + int64(i)*minuteMs, RTT: rtt})
	}

	week := 7 * 24 * time.Hour
	got := historySince(m.history, 0, week.Milliseconds())
	step := int64(14) * minuteMs // 7 days / 720 points, rounded up to whole minutes
	if len(got) == 0 || len(got) > historyPoints || got[0].Ms != step {
		t.Fatalf("got %d points of %d ms, want at most %d of %d ms", len(got), got[0].Ms, historyPoints, step)
	}
	sent := 0
	for _, b := range got {
		sent += b.Sent
	}
	if sent != 3*24*60 {
		t.Fatalf("merged points hold %d pings, want %d", sent, 3*24*60)
	}
	if b := got[100/14]; b.Max != 50 || b.Min != 10 {
		t.Fatalf("period with the slow ping = %+v, want min 10 max 50", b)
	}

	// Only the minutes in the window are returned.
	from := base + int64(3*24*60-30)*minuteMs
	if got := historySince(m.history, from, time.Hour.Milliseconds()); len(got) != 30 {
		t.Fatalf("last 30 minutes: got %d points", len(got))
	}
}

func TestStateUsesHistoryForLongWindows(t *testing.T) {
	m, _ := run(t, 1, true, []bool{true, false, true}) // pings every 100 ms

	short := m.State(5 * time.Minute) // 3000 pings fit in the raw buffer
	if len(short.Samples) == 0 || len(short.History) != 0 {
		t.Fatalf("5 min: want raw samples only, got %d samples, %d history", len(short.Samples), len(short.History))
	}
	for _, w := range []time.Duration{time.Hour, 24 * time.Hour} { // too many pings, or too long
		st := m.State(w)
		if len(st.Samples) != 0 || len(st.History) == 0 {
			t.Fatalf("%v: want history only, got %d samples, %d history", w, len(st.Samples), len(st.History))
		}
		sent, lost := 0, 0
		for _, b := range st.History {
			sent, lost = sent+b.Sent, lost+b.Lost
		}
		if sent != short.Sent || lost != 1 {
			t.Fatalf("%v: history holds %d sent / %d lost, want %d / 1", w, sent, lost, short.Sent)
		}
	}
}
