// Package ping sends single ICMP echo requests without administrator rights:
// through the ICMP helper API on Windows and the system ping command elsewhere.
package ping

import "errors"

// ErrTimeout means no reply came within the timeout.
var ErrTimeout = errors.New("request timed out")
