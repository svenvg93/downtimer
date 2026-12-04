//go:build !windows

package main

import (
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"time"
)

// Fallback for macOS/Linux: uses the system ping command (no root needed).

type execPinger struct{}

func newPinger() (pinger, error) { return execPinger{}, nil }

func (execPinger) Close() {}

var rttRe = regexp.MustCompile(`time[=<]([\d.]+) ?ms`)

// pingArgs builds the arguments for one ping. The unit of -W differs per OS:
// milliseconds on macOS/BSD, whole seconds on Linux.
func pingArgs(goos string, ip net.IP, timeout time.Duration) []string {
	var wait string
	switch goos {
	case "darwin", "freebsd", "netbsd", "openbsd", "dragonfly":
		ms := timeout.Milliseconds()
		if ms < 1 {
			ms = 1
		}
		wait = strconv.FormatInt(ms, 10)
	default:
		secs := int((timeout + time.Second - 1) / time.Second) // round up
		if secs < 1 {
			secs = 1
		}
		wait = strconv.Itoa(secs)
	}
	return []string{"-c", "1", "-W", wait, ip.String()}
}

func (execPinger) Ping(ip net.IP, timeout time.Duration) (time.Duration, error) {
	out, err := exec.Command("ping", pingArgs(runtime.GOOS, ip, timeout)...).CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("Request timed out")
	}
	m := rttRe.FindSubmatch(out)
	if m == nil {
		return 0, fmt.Errorf("Request timed out")
	}
	ms, _ := strconv.ParseFloat(string(m[1]), 64)
	return time.Duration(ms * float64(time.Millisecond)), nil
}
