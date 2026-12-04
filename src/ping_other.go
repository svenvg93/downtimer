//go:build !windows

package main

import (
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

// Fallback for macOS/Linux: uses the system ping command (no root needed).

type execPinger struct{}

func newPinger() (pinger, error) { return execPinger{}, nil }

func (execPinger) Close() {}

var rttRe = regexp.MustCompile(`time[=<]([\d.]+) ?ms`)

func (execPinger) Ping(ip net.IP, timeout time.Duration) (time.Duration, error) {
	secs := int(timeout.Seconds())
	if secs < 1 {
		secs = 1
	}
	out, err := exec.Command("ping", "-c", "1", "-W", strconv.Itoa(secs), ip.String()).CombinedOutput()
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
