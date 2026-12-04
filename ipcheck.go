package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// IPChecker looks up the public (external) IP address of this connection at a
// regular interval and records every change.

var defaultIPServices = []string{
	"https://api.ipify.org",
	"https://ipv4.icanhazip.com",
	"https://checkip.amazonaws.com",
}

type IPChange struct {
	T   int64  `json:"t"` // unix ms
	Old string `json:"old"`
	New string `json:"new"`
}

type IPState struct {
	Enabled     bool       `json:"enabled"`
	IntervalSec int        `json:"intervalSec"`
	Current     string     `json:"current"`
	Since       int64      `json:"since,omitempty"`     // when the current IP was first seen
	LastCheck   int64      `json:"lastCheck,omitempty"` // last check attempt
	LastErr     string     `json:"lastErr,omitempty"`
	Changes     []IPChange `json:"changes"`
}

type IPChecker struct {
	mu       sync.Mutex
	services []string
	interval time.Duration
	client   *http.Client
	logEvent func(level, msg string)
	// OnChecked is called after every check (without holding the checker's lock).
	OnChecked func(started time.Time, ip string, ok bool)
	current   string
	since     time.Time
	lastCheck time.Time
	lastErr   string
	changes   []IPChange
	checkNow  chan struct{}
}

func NewIPChecker(interval time.Duration, services []string, logEvent func(level, msg string)) *IPChecker {
	return &IPChecker{
		services: services,
		interval: interval,
		client:   &http.Client{Timeout: 5 * time.Second}, // uses the system/env proxy settings
		logEvent: logEvent,
		checkNow: make(chan struct{}, 1),
	}
}

// Run checks immediately and then every interval, or sooner when CheckSoon is called.
func (c *IPChecker) Run(ctx context.Context) {
	if c.interval <= 0 {
		return
	}
	t := time.NewTicker(c.interval)
	defer t.Stop()
	for {
		c.Check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-c.checkNow:
			t.Reset(c.interval)
		}
	}
}

// CheckSoon asks for a check without waiting for it (safe to call while holding other locks).
func (c *IPChecker) CheckSoon() {
	select {
	case c.checkNow <- struct{}{}:
	default:
	}
}

func (c *IPChecker) Check(ctx context.Context) {
	started := time.Now()
	ip, err := c.lookup(ctx)
	now := time.Now()

	var events [][2]string
	c.mu.Lock()
	c.lastCheck = now
	if err != nil {
		if c.lastErr == "" {
			events = append(events, [2]string{"info", "External IP check failed: " + err.Error()})
		}
		c.lastErr = err.Error()
	} else {
		if c.lastErr != "" && c.current != "" {
			events = append(events, [2]string{"info", "External IP check works again"})
		}
		c.lastErr = ""
		switch {
		case c.current == "":
			events = append(events, [2]string{"info", "External IP address: " + ip})
			c.current, c.since = ip, now
		case ip != c.current:
			events = append(events, [2]string{"ip", fmt.Sprintf("EXTERNAL IP CHANGED from %s to %s", c.current, ip)})
			c.changes = append(c.changes, IPChange{T: now.UnixMilli(), Old: c.current, New: ip})
			c.current, c.since = ip, now
		}
	}
	c.mu.Unlock()

	for _, e := range events {
		c.logEvent(e[0], e[1])
	}
	if c.OnChecked != nil {
		c.OnChecked(started, ip, err == nil)
	}
}

// Current returns the last known external IP and whether checking is on.
func (c *IPChecker) Current() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current, c.interval > 0
}

func (c *IPChecker) lookup(ctx context.Context) (string, error) {
	var lastErr error
	for _, url := range c.services {
		ip, err := c.fetch(ctx, url)
		if err == nil {
			return ip, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("no IP service reachable (%v)", lastErr)
}

func (c *IPChecker) fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "downtimer/"+version)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 100))
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(body))
	if net.ParseIP(s) == nil {
		return "", fmt.Errorf("%s: unexpected answer", url)
	}
	return s, nil
}

func (c *IPChecker) State() IPState {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := IPState{
		Enabled:     c.interval > 0,
		IntervalSec: int(c.interval / time.Second),
		Current:     c.current,
		LastErr:     c.lastErr,
		Changes:     []IPChange{},
	}
	if !c.since.IsZero() {
		s.Since = c.since.UnixMilli()
	}
	if !c.lastCheck.IsZero() {
		s.LastCheck = c.lastCheck.UnixMilli()
	}
	for i := len(c.changes) - 1; i >= 0; i-- {
		s.Changes = append(s.Changes, c.changes[i])
	}
	return s
}
