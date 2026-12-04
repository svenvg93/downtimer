package main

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

func (s *scriptPinger) Close() {}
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
	return 0, errors.New("Request timed out")
}

func run(t *testing.T, threshold int, after bool, script []bool) (*Monitor, State) {
	t.Helper()
	dir := t.TempDir()
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: threshold}
	m, err := NewMonitor(cfg, &scriptPinger{script: script, after: after}, dir)
	if err != nil {
		t.Fatal(err)
	}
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
	csv, err := os.ReadFile(m.csvPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(csv)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], ";3;Request timed out;") {
		t.Fatalf("unexpected CSV:\n%s", csv)
	}
}

func TestThresholdIgnoresSingleLoss(t *testing.T) {
	// one lost ping is not an outage with threshold 2, two in a row is
	_, st := run(t, 2, true, []bool{true, false, true, false, false, true})
	if len(st.Outages) != 1 || st.Outages[0].Missed != 2 || st.Lost != 3 {
		t.Fatalf("want 1 outage of 2 missed pings and 3 lost in total, got %+v lost=%d", st.Outages, st.Lost)
	}
}

func TestOutageCSVHasExternalIPs(t *testing.T) {
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	m, err := NewMonitor(cfg, &scriptPinger{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	ip := "203.0.113.10"
	m.ExternalIP = func() (string, bool) { mu.Lock(); defer mu.Unlock(); return ip, true }

	start := time.Now()
	m.record(cfg, start, 0, errors.New("Request timed out"))       // outage starts, IP before = .10
	m.record(cfg, start.Add(time.Second), 5*time.Millisecond, nil) // outage ends
	if _, err := os.Stat(m.csvPath); err == nil {
		t.Fatal("row written before the IP check finished")
	}
	if st := m.State(time.Hour); !st.Outages[0].IPPending {
		t.Fatal("outage should be waiting for the IP check")
	}

	m.IPChecked(start, "203.0.113.10", true) // a check that started before the outage ended: ignored
	if _, err := os.Stat(m.csvPath); err == nil {
		t.Fatal("an IP check that started during the outage was used")
	}

	mu.Lock()
	ip = "198.51.100.7"
	mu.Unlock()
	m.IPChecked(time.Now(), "198.51.100.7", true)

	csv, err := os.ReadFile(m.csvPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(csv)), "\n")
	if !strings.HasSuffix(lines[0], ";ExternalIPBefore;ExternalIPAfter;ExternalIPChanged") ||
		!strings.HasSuffix(lines[1], ";203.0.113.10;198.51.100.7;yes") {
		t.Fatalf("unexpected CSV:\n%s", csv)
	}
}

func TestPendingIPSavedOnStop(t *testing.T) {
	cfg := Config{Target: "10.0.0.1", IntervalMs: 100, TimeoutMs: 100, FailThreshold: 1}
	m, _ := NewMonitor(cfg, &scriptPinger{after: true}, t.TempDir())
	m.ExternalIP = func() (string, bool) { return "203.0.113.10", true }
	m.Start()
	m.record(cfg, time.Now(), 0, errors.New("Request timed out"))
	m.record(cfg, time.Now(), 5*time.Millisecond, nil)
	m.Stop("stopped") // no IP check came: must still be saved
	csv, _ := os.ReadFile(m.csvPath)
	if !strings.Contains(string(csv), ";203.0.113.10;203.0.113.10;no") {
		t.Fatalf("pending outage not saved on stop:\n%s", csv)
	}
}

func TestOngoingOutageSavedOnStop(t *testing.T) {
	m, _ := run(t, 1, false, []bool{true})
	csv, _ := os.ReadFile(filepath.Clean(m.csvPath))
	if !strings.Contains(string(csv), ";stopped") {
		t.Fatalf("ongoing outage not saved on stop:\n%s", csv)
	}
}
