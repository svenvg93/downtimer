package ipcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIPCheckerDetectsChange(t *testing.T) {
	var mu sync.Mutex
	answer := "203.0.113.10\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>not an ip</html>"))
	}))
	defer broken.Close()

	var events []string
	c := New(time.Minute, []string{broken.URL, srv.URL}, "test", func(level, msg string) {
		events = append(events, level+": "+msg)
	})
	ctx := context.Background()

	c.Check(ctx) // first IP
	c.Check(ctx) // same IP: no change
	mu.Lock()
	answer = "198.51.100.7"
	mu.Unlock()
	c.Check(ctx) // changed

	st := c.State()
	if st.Current != "198.51.100.7" || st.LastErr != "" {
		t.Fatalf("unexpected state %+v", st)
	}
	if len(st.Changes) != 1 || st.Changes[0].Old != "203.0.113.10" || st.Changes[0].New != "198.51.100.7" {
		t.Fatalf("want one change 203.0.113.10 -> 198.51.100.7, got %+v", st.Changes)
	}
	all := strings.Join(events, "\n")
	if len(events) != 2 || !strings.Contains(all, "External IP address: 203.0.113.10") ||
		!strings.Contains(all, "EXTERNAL IP CHANGED from 203.0.113.10 to 198.51.100.7") {
		t.Fatalf("unexpected events:\n%s", all)
	}
}

func TestIPCheckerFailureLoggedOnce(t *testing.T) {
	var events []string
	c := New(time.Minute, []string{"http://127.0.0.1:1"}, "test", func(level, msg string) {
		events = append(events, msg)
	})
	c.Check(context.Background())
	c.Check(context.Background())
	if st := c.State(); st.LastErr == "" || st.Current != "" {
		t.Fatalf("want an error and no IP, got %+v", st)
	}
	if len(events) != 1 {
		t.Fatalf("want the failure logged once, got %v", events)
	}
}
