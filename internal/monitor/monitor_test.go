package monitor

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// scriptPinger replies according to a script: true = reply, false = timeout.
// After the script runs out it answers with 'after'.
type scriptPinger struct {
	mu     sync.Mutex
	script []bool
	after  bool // reply to use once the script runs out
}

func (s *scriptPinger) Ping(net.IP, time.Duration) (time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ok := s.after
	if len(s.script) > 0 {
		ok, s.script = s.script[0], s.script[1:]
	}
	if ok {
		return 5 * time.Millisecond, nil
	}
	return 0, errors.New("request timed out")
}

func run(t *testing.T, threshold int, after bool, script []bool) (*Monitor, State) {
	t.Helper()
	dir := t.TempDir()
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: threshold}
	m, err := New(cfg, &scriptPinger{script: script, after: after}, Options{LogDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	m.Start()
	time.Sleep(time.Duration(len(script)+3) * 100 * time.Millisecond)
	st := m.State(time.Hour)
	m.Stop("stopped")
	return m, st
}

func TestOutageStartsAndEnds(t *testing.T) {
	// up, up, 3 timeouts, up, up
	m, st := run(t, 1, true, []bool{true, true, false, false, false, true, true})
	if len(st.Outages) != 1 {
		t.Fatalf("want 1 outage, got %d", len(st.Outages))
	}
	o := st.Outages[0]
	if o.Ongoing || o.Missed != 3 {
		t.Fatalf("want closed outage with 3 missed pings, got %+v", o)
	}
	if o.DurationSec < 0.25 || o.DurationSec > 0.6 {
		t.Fatalf("duration %.2fs, want about 0.3s", o.DurationSec)
	}
	if st.Status != "up" || st.Lost != 3 {
		t.Fatalf("want status up with 3 lost, got %s / %d", st.Status, st.Lost)
	}
	if o.Reason != "Request timed out" {
		t.Fatalf("reason %q, want %q", o.Reason, "Request timed out")
	}
	log, _ := os.ReadFile(m.LogPath())
	if !strings.Contains(string(log), "OUTAGE STARTED") || !strings.Contains(string(log), "OUTAGE ENDED - 10.0.0.1 was down for") {
		t.Fatalf("outage missing from the event log:\n%s", log)
	}
}

func TestThresholdIgnoresSingleLoss(t *testing.T) {
	// one lost ping is not an outage with threshold 2, two in a row is
	_, st := run(t, 2, true, []bool{true, false, true, false, false, true})
	if len(st.Outages) != 1 || st.Outages[0].Missed != 2 || st.Lost != 3 {
		t.Fatalf("want 1 outage of 2 missed pings and 3 lost in total, got %+v lost=%d", st.Outages, st.Lost)
	}
}

func TestOutageHasExternalIPs(t *testing.T) {
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	m, err := New(cfg, &scriptPinger{}, Options{LogDir: t.TempDir(), TrackIP: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	m.IPChecked(time.Now(), "203.0.113.10", true) // the IP before the outage

	start := time.Now()
	m.record(cfg, start, 0, errors.New("request timed out"))       // outage starts, IP before = .10
	m.record(cfg, start.Add(time.Second), 5*time.Millisecond, nil) // outage ends
	if st := m.State(time.Hour); !st.Outages[0].IPPending {
		t.Fatal("outage should be waiting for the IP check")
	}

	// A check that started before the outage ended is ignored. Use a time clearly
	// before the end: Windows' clock is too coarse to tell start and end apart.
	m.IPChecked(start.Add(-time.Second), "203.0.113.10", true)
	if st := m.State(time.Hour); !st.Outages[0].IPPending {
		t.Fatal("an IP check that started during the outage was used")
	}

	m.IPChecked(time.Now(), "198.51.100.7", true)

	o := m.State(time.Hour).Outages[0]
	if o.IPPending || o.IPBefore != "203.0.113.10" || o.IPAfter != "198.51.100.7" || o.IPChanged != "yes" {
		t.Fatalf("want IP 203.0.113.10 -> 198.51.100.7 (changed), got %+v", o)
	}
}

func TestPendingIPFilledOnStop(t *testing.T) {
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	m, err := New(cfg, &scriptPinger{after: true}, Options{LogDir: t.TempDir(), TrackIP: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	m.IPChecked(time.Now(), "203.0.113.10", true)
	m.Start()
	m.record(cfg, time.Now(), 0, errors.New("request timed out"))
	m.record(cfg, time.Now(), 5*time.Millisecond, nil)
	m.Stop("stopped") // no IP check came: use the last known IP
	if o := m.State(time.Hour).Outages[0]; o.IPPending || o.IPAfter != "203.0.113.10" || o.IPChanged != "no" {
		t.Fatalf("pending outage got no IP after stop: %+v", o)
	}
}

func TestOngoingOutageClosedOnStop(t *testing.T) {
	m, _ := run(t, 1, false, []bool{true})
	if o := m.State(time.Hour).Outages[0]; o.Ongoing || o.Note != "stopped" {
		t.Fatalf("ongoing outage not closed on stop: %+v", o)
	}
}

func TestRestartAddsToTheSameLog(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	for range 2 {
		m, err := New(cfg, &scriptPinger{}, Options{LogDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		m.Event("info", "run done")
		if err := m.Close(); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "events.log" {
		t.Fatalf("want only events.log, got %v", entries)
	}
	log, _ := os.ReadFile(filepath.Join(dir, "events.log"))
	if strings.Count(string(log), "run done") != 2 || !strings.Contains(string(log), "\n\n") {
		t.Fatalf("want both runs in events.log, split by a blank line:\n%s", log)
	}
}

func TestRecoverCallbackRunsWithoutLock(t *testing.T) {
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	called := make(chan struct{}, 1)
	var m *Monitor
	m, err := New(cfg, &scriptPinger{script: []bool{false}, after: true}, Options{
		LogDir: t.TempDir(),
		OnRecover: func() {
			m.Event("info", "recovered") // takes the lock: would deadlock if it were held
			called <- struct{}{}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	m.Start()
	defer m.Stop("stopped")
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("OnRecover was not called")
	}
}

func TestSentence(t *testing.T) {
	for in, want := range map[string]string{"request timed out": "Request timed out", "": "", "DNS lookup failed": "DNS lookup failed"} {
		if got := sentence(in); got != want {
			t.Errorf("sentence(%q) = %q, want %q", in, got, want)
		}
	}
}
