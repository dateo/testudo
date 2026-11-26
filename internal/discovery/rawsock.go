package discovery

import (
	"errors"
	"os"
)

// ErrNoRawSockets refuses a scan that needs raw sockets in a process that
// has none, before nmap starts and fails on its own.
var ErrNoRawSockets = errors.New("this scan needs raw sockets: run Testudo as root or give it CAP_NET_RAW")

// RawSocketAccess is how the process may open raw sockets.
type RawSocketAccess int

const (
	RawNone       RawSocketAccess = iota
	RawRoot                       // effective user root: nmap sees it
	RawCapability                 // CAP_NET_RAW without root: nmap needs --privileged
)

// RawSockets reports how this process may open raw sockets. Tests replace
// it.
var RawSockets = func() RawSocketAccess {
	if os.Geteuid() == 0 {
		return RawRoot
	}
	if hasNetRaw() {
		return RawCapability
	}
	return RawNone
}
