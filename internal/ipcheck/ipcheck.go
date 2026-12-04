// Package ipcheck looks up the public (external) IP address of this connection
// at a regular interval and records every change.
package ipcheck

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

// DefaultServices answer a plain GET with the caller's IP address as text.
var DefaultServices = []string{
	"https://api.ipify.org",
	"https://ipv4.icanhazip.com",
	"https://checkip.amazonaws.com",
}

// Change is one change of the external IP address.
type Change struct {
	T   int64  `json:"t"` // unix ms
	Old string `json:"old"`
	New string `json:"new"`
}

// State is the checker's state for the dashboard.
type State struct {
	Enabled     bool     `json:"enabled"`
	IntervalSec int      `json:"intervalSec"`
	Current     string   `json:"current"`
	Since       int64    `json:"since,omitempty"`     // when the current IP was first seen
	LastCheck   int64    `json:"lastCheck,omitempty"` // last check attempt
	LastErr     string   `json:"lastErr,omitempty"`
	Changes     []Change `json:"changes"`
}

// Checker looks up the external IP address and records every change.
type Checker struct {
	mu        sync.Mutex
	services  []string
	interval  time.Duration
	userAgent string
	client    *http.Client
	logEvent  func(level, msg string)
	// OnChecked is called after every check (without holding the checker's lock).
	OnChecked func(started time.Time, ip string, ok bool)
	current   string
	since     time.Time
	lastCheck time.Time
	lastErr   string
	changes   []Change
	checkNow  chan struct{}
}

// New returns a Checker that asks the services in order until one answers.
// An interval of 0 turns checking off. logEvent receives every change and failure.
func New(interval time.Duration, services []string, userAgent string, logEvent func(level, msg string)) *Checker {
	return &Checker{
		services:  services,
		interval:  interval,
		userAgent: userAgent,
		client:    &http.Client{Timeout: 5 * time.Second}, // uses the system/env proxy settings
		logEvent:  logEvent,
		checkNow:  make(chan struct{}, 1),
	}
}

// Run checks immediately and then every interval, or sooner when CheckSoon is called.
func (c *Checker) Run(ctx context.Context) {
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
func (c *Checker) CheckSoon() {
	select {
	case c.checkNow <- struct{}{}:
	default:
	}
}

// Check looks up the external IP address once.
func (c *Checker) Check(ctx context.Context) {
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
			c.changes = append(c.changes, Change{T: now.UnixMilli(), Old: c.current, New: ip})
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
func (c *Checker) Current() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current, c.interval > 0
}

func (c *Checker) lookup(ctx context.Context) (string, error) {
	var lastErr error
	for _, url := range c.services {
		ip, err := c.fetch(ctx, url)
		if err == nil {
			return ip, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("no IP service reachable: %w", lastErr)
}

func (c *Checker) fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }() // read-only: a close error changes nothing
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

// State returns a snapshot for the dashboard, newest change first.
func (c *Checker) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := State{
		Enabled:     c.interval > 0,
		IntervalSec: int(c.interval / time.Second),
		Current:     c.current,
		LastErr:     c.lastErr,
		Changes:     []Change{},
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
