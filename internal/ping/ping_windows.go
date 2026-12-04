//go:build windows

package ping

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Uses the Windows ICMP helper API (IcmpSendEcho), the same thing ping.exe uses.
// Unlike raw sockets this needs no administrator rights.

var (
	iphlpapi        = syscall.NewLazyDLL("iphlpapi.dll")
	procCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
)

// icmpStatusErr maps IP_STATUS codes to errors.
var icmpStatusErr = map[uint32]error{
	11002: errors.New("destination net unreachable"),
	11003: errors.New("destination host unreachable"),
	11004: errors.New("destination protocol unreachable"),
	11005: errors.New("destination port unreachable"),
	11010: ErrTimeout,
	11013: errors.New("TTL expired in transit"),
	11050: errors.New("general failure"),
}

// Pinger sends ICMP echo requests through the Windows ICMP helper API.
type Pinger struct {
	mu     sync.Mutex
	handle uintptr
}

// New opens an ICMP handle. Call Close when done.
func New() (*Pinger, error) {
	h, _, err := procCreateFile.Call()
	if h == 0 || h == ^uintptr(0) {
		return nil, fmt.Errorf("IcmpCreateFile failed: %w", err)
	}
	return &Pinger{handle: h}, nil
}

// Close releases the ICMP handle.
func (p *Pinger) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != 0 {
		_, _, _ = procCloseHandle.Call(p.handle)
		p.handle = 0
	}
}

// Ping sends one echo request to ip and returns the round-trip time.
func (p *Pinger) Ping(ip net.IP, timeout time.Duration) (time.Duration, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	ip4 := ip.To4()
	if ip4 == nil {
		return 0, fmt.Errorf("only IPv4 is supported")
	}
	addr := binary.LittleEndian.Uint32(ip4) // IPAddr: bytes in network order in memory

	payload := []byte("downtimer-downtimer-downtimer-ab") // 32 bytes, like ping.exe
	// Reply buffer: ICMP_ECHO_REPLY + payload + room for an ICMP error message.
	reply := make([]byte, 64+len(payload)+8+64)
	ms := uint32(timeout / time.Millisecond)
	if ms == 0 {
		ms = 1
	}

	start := time.Now()
	n, _, callErr := procSendEcho.Call(
		p.handle,
		uintptr(addr),
		uintptr(unsafe.Pointer(&payload[0])),
		uintptr(len(payload)),
		0,
		uintptr(unsafe.Pointer(&reply[0])),
		uintptr(len(reply)),
		uintptr(ms),
	)
	elapsed := time.Since(start)

	if n == 0 {
		var errno syscall.Errno
		if errors.As(callErr, &errno) {
			if e, ok := icmpStatusErr[uint32(errno)]; ok {
				return 0, e
			}
		}
		return 0, fmt.Errorf("ping failed: %w", callErr)
	}

	// ICMP_ECHO_REPLY starts with: Address uint32, Status uint32, RoundTripTime uint32
	status := binary.LittleEndian.Uint32(reply[4:8])
	rtt := binary.LittleEndian.Uint32(reply[8:12])
	if status != 0 {
		if e, ok := icmpStatusErr[status]; ok {
			return 0, e
		}
		return 0, fmt.Errorf("ICMP status %d", status)
	}
	d := time.Duration(rtt) * time.Millisecond
	if rtt == 0 && elapsed < time.Millisecond {
		d = elapsed // sub-millisecond reply: use our own measurement
	}
	return d, nil
}
