//go:build !windows

package ping

import (
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"time"
)

// Fallback for macOS/Linux: uses the system ping command (no root needed).

// Pinger runs the system ping command once per ping.
type Pinger struct{}

// New returns a Pinger. It never fails; the error is there to match Windows.
func New() (*Pinger, error) { return &Pinger{}, nil }

// Close does nothing; it is there to match Windows.
func (*Pinger) Close() {}

var rttRe = regexp.MustCompile(`time[=<]([\d.]+) ?ms`)

// pingArgs builds the arguments for one ping. -n prints addresses only, so
// ping does not wait for a reverse DNS lookup. The timeout flags differ per OS.
func pingArgs(goos string, ip net.IP, timeout time.Duration) []string {
	secs := strconv.Itoa(ceilSeconds(timeout))
	switch goos {
	case "darwin", "freebsd", "netbsd", "openbsd", "dragonfly":
		// -W is the wait for a reply in ms, but without a reply ping still
		// waits about 2 s; -t caps the whole run (whole seconds).
		ms := max(timeout.Milliseconds(), 1)
		return []string{"-n", "-c", "1", "-W", strconv.FormatInt(ms, 10), "-t", secs, ip.String()}
	default:
		// Linux: -W is the wait for a reply in whole seconds.
		return []string{"-n", "-c", "1", "-W", secs, ip.String()}
	}
}

// ceilSeconds rounds d up to whole seconds, at least 1.
func ceilSeconds(d time.Duration) int {
	return max(int((d+time.Second-1)/time.Second), 1)
}

// Ping sends one echo request to ip and returns the round-trip time.
func (*Pinger) Ping(ip net.IP, timeout time.Duration) (time.Duration, error) {
	out, err := exec.Command("ping", pingArgs(runtime.GOOS, ip, timeout)...).CombinedOutput()
	if err != nil {
		return 0, ErrTimeout
	}
	m := rttRe.FindSubmatch(out)
	if m == nil {
		return 0, ErrTimeout
	}
	ms, _ := strconv.ParseFloat(string(m[1]), 64)
	return time.Duration(ms * float64(time.Millisecond)), nil
}
