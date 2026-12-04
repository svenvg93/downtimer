package server

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/svenvg93/downtimer/internal/ipcheck"
	"github.com/svenvg93/downtimer/internal/monitor"
)

type okPinger struct{}

func (okPinger) Ping(net.IP, time.Duration) (time.Duration, error) { return time.Millisecond, nil }

func newTestHandler(t *testing.T, lan bool) (http.Handler, chan string) {
	t.Helper()
	cfg := monitor.Config{Target: "10.0.0.1", IntervalMs: 1000, TimeoutMs: 1000, FailThreshold: 1}
	mon, err := monitor.New(cfg, okPinger{}, monitor.Options{LogDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mon.Close() })
	ipc := ipcheck.New(0, nil, "test", mon.Event)
	quit := make(chan string, 1)
	return New(mon, ipc, "v9.9.9", quit, lan), quit
}

func do(h http.Handler, method, host, path string, header bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader("{}"))
	if header {
		r.Header.Set("X-Downtimer", "1")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAccessRules(t *testing.T) {
	h, quit := newTestHandler(t, false)
	cases := []struct {
		name, method, host, path string
		header                   bool
		want                     int
	}{
		{"dashboard", "GET", "localhost:8080", "/", false, http.StatusOK},
		{"state", "GET", "127.0.0.1:8080", "/api/state", false, http.StatusOK},
		{"other host (DNS rebinding)", "GET", "evil.example:8080", "/api/state", false, http.StatusForbidden},
		{"POST without header", "POST", "localhost:8080", "/api/quit", false, http.StatusForbidden},
		{"GET on a POST route", "GET", "localhost:8080", "/api/quit", true, http.StatusNotFound},
		{"POST with header", "POST", "localhost:8080", "/api/quit", true, http.StatusOK},
	}
	for _, c := range cases {
		if got := do(h, c.method, c.host, c.path, c.header).Code; got != c.want {
			t.Errorf("%s: %s %s = %d, want %d", c.name, c.method, c.path, got, c.want)
		}
	}
	select {
	case <-quit:
	default:
		t.Error("POST /api/quit did not ask the app to stop")
	}
}

func TestStateIncludesIPAndVersion(t *testing.T) {
	h, _ := newTestHandler(t, false)
	w := do(h, "GET", "localhost", "/api/state", false)
	var st map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st["version"] != "v9.9.9" {
		t.Errorf("version = %v", st["version"])
	}
	if _, ok := st["externalIp"].(map[string]any); !ok {
		t.Errorf("externalIp missing: %v", st["externalIp"])
	}
	if st["status"] != "stopped" {
		t.Errorf("monitor fields not at the top level: status = %v", st["status"])
	}
}

func TestConfigRejectsInvalidSettings(t *testing.T) {
	h, _ := newTestHandler(t, false)
	r := httptest.NewRequest("POST", "http://localhost/api/config", strings.NewReader(`{"target":" ","intervalMs":1000,"timeoutMs":1000,"failThreshold":1}`))
	r.Header.Set("X-Downtimer", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "target is empty") {
		t.Fatalf("got %d %q, want 400 target is empty", w.Code, w.Body.String())
	}
}

func TestLANAccess(t *testing.T) {
	cases := []struct {
		name, host string
		lan        bool
		want       int
	}{
		{"local only: IP address refused", "192.168.1.20:8080", false, http.StatusForbidden},
		{"lan: localhost", "localhost:8080", true, http.StatusOK},
		{"lan: IPv4 address", "192.168.1.20:8080", true, http.StatusOK},
		{"lan: IPv6 address", "[fe80::1]:8080", true, http.StatusOK},
		{"lan: other name (DNS rebinding)", "evil.example:8080", true, http.StatusForbidden},
	}
	for _, c := range cases {
		h, _ := newTestHandler(t, c.lan)
		if got := do(h, "GET", c.host, "/api/state", false).Code; got != c.want {
			t.Errorf("%s: GET /api/state = %d, want %d", c.name, got, c.want)
		}
	}
	// The custom header is still needed to change anything, also from the network.
	h, _ := newTestHandler(t, true)
	if got := do(h, "POST", "192.168.1.20:8080", "/api/stop", false).Code; got != http.StatusForbidden {
		t.Errorf("lan: POST without header = %d, want %d", got, http.StatusForbidden)
	}
}
