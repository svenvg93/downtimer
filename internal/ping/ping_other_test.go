//go:build !windows

package ping

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestPingArgsWaitUnit(t *testing.T) {
	ip := net.ParseIP("8.8.8.8")
	cases := []struct {
		goos    string
		timeout time.Duration
		want    string
	}{
		{"darwin", time.Second, "-n -c 1 -W 1000 -t 1 8.8.8.8"},
		{"darwin", 250 * time.Millisecond, "-n -c 1 -W 250 -t 1 8.8.8.8"},
		{"darwin", 1500 * time.Millisecond, "-n -c 1 -W 1500 -t 2 8.8.8.8"},
		{"linux", time.Second, "-n -c 1 -W 1 8.8.8.8"},
		{"linux", 1500 * time.Millisecond, "-n -c 1 -W 2 8.8.8.8"},
		{"linux", 200 * time.Millisecond, "-n -c 1 -W 1 8.8.8.8"},
	}
	for _, c := range cases {
		got := strings.Join(pingArgs(c.goos, ip, c.timeout), " ")
		if got != c.want {
			t.Errorf("pingArgs(%s, %v) = %q, want %q", c.goos, c.timeout, got, c.want)
		}
	}
}
