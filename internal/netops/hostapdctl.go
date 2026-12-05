package netops

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// The neighbors of a Wi-Fi access point (docs/decisions/0039-wifi-roaming.md,
// R4): the other access points of its roaming group, which hostapd hands
// clients in neighbor reports (802.11k). They come from the other members
// at run time, so the engine sets them through hostapd's control socket,
// which only root reaches.

// OpHostapdNeighbors makes a BSS's neighbor list match Op.Hostapd: the
// entries it names are set, other foreign entries removed; the BSS's own
// entries stay.
const OpHostapdNeighbors OpKind = "hostapd_neighbors"

// HostapdCtrlDir is where Testudo's hostapd keeps its control sockets
// (testudo-hostapd@.service has PrivateTmp, so the client's socket is
// made there too). A variable for the tests.
var HostapdCtrlDir = "/run/testudo-wifi/hostapd"

// HostapdNeighbor is one neighbor: its BSSID, its SSID and its neighbor
// report element, both as hex.
type HostapdNeighbor struct {
	BSSID string `json:"bssid"`
	SSID  string `json:"ssid"`
	NR    string `json:"nr"`
}

// HostapdNeighbors is the neighbor list of the BSS on Device.
type HostapdNeighbors struct {
	Device    string            `json:"device"`
	Neighbors []HostapdNeighbor `json:"neighbors"`
}

// MaxHostapdNeighbors bounds a list: a group has at most 8 members.
const MaxHostapdNeighbors = 16

var (
	hapdDevRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,14}$`)
	hexRe     = regexp.MustCompile(`^(?:[0-9a-f]{2})+$`)
)

// Check refuses what would not be one plain control command per entry.
func (r HostapdNeighbors) Check() error {
	if !hapdDevRe.MatchString(r.Device) {
		return fmt.Errorf("hostapd neighbors: bad device %q", r.Device)
	}
	if len(r.Neighbors) > MaxHostapdNeighbors {
		return fmt.Errorf("hostapd neighbors: at most %d", MaxHostapdNeighbors)
	}
	for _, n := range r.Neighbors {
		if _, err := parseMAC6(n.BSSID); err != nil {
			return fmt.Errorf("hostapd neighbors: bad bssid %q", n.BSSID)
		}
		if !hexRe.MatchString(n.SSID) || len(n.SSID) > 64 {
			return fmt.Errorf("hostapd neighbors: bad ssid for %s", n.BSSID)
		}
		// BSSID, BSSID information, class, channel, PHY type; optional
		// subelements after them.
		if !hexRe.MatchString(n.NR) || len(n.NR) < 26 || len(n.NR) > 512 {
			return fmt.Errorf("hostapd neighbors: bad neighbor report for %s", n.BSSID)
		}
	}
	return nil
}

func parseMAC6(s string) (string, error) {
	m, err := net.ParseMAC(s)
	if err != nil || len(m) != 6 {
		return "", errors.New("not a MAC")
	}
	return m.String(), nil
}

// SetHostapdNeighbors makes the BSS's neighbors the list. It is a
// mutation.
func (w *Writer) SetHostapdNeighbors(req HostapdNeighbors) error {
	if !w.AllowWrites {
		return fmt.Errorf("hostapd neighbors: %w", ErrWritesDisabled)
	}
	if err := req.Check(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpHostapdNeighbors, Hostapd: &req})
}

// hapdQuery is how the privileged side talks to hostapd; a variable for
// the tests.
var hapdQuery = hostapdCommand

var hapdSeq atomic.Uint64

// hostapdCommand sends one control command to the BSS's socket and returns
// the answer.
func hostapdCommand(device, cmd string) (string, error) {
	local := filepath.Join(HostapdCtrlDir, fmt.Sprintf("testudo.%d.%d", os.Getpid(), hapdSeq.Add(1)))
	_ = os.Remove(local)
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: local, Net: "unixgram"})
	if err != nil {
		return "", err
	}
	defer os.Remove(local)
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	to := &net.UnixAddr{Name: filepath.Join(HostapdCtrlDir, device), Net: "unixgram"}
	if _, err := conn.WriteToUnix([]byte(cmd), to); err != nil {
		return "", fmt.Errorf("hostapd on %s: %w", device, err)
	}
	buf := make([]byte, 16384)
	n, _, err := conn.ReadFromUnix(buf)
	if err != nil {
		return "", fmt.Errorf("hostapd on %s: %w", device, err)
	}
	return string(buf[:n]), nil
}

// syncHostapdNeighbors runs on the privileged side.
func syncHostapdNeighbors(req HostapdNeighbors) error {
	if err := req.Check(); err != nil {
		return err
	}
	status, err := hapdQuery(req.Device, "STATUS")
	if err != nil {
		return err
	}
	own := map[string]bool{}
	for _, l := range strings.Split(status, "\n") {
		if k, v, ok := strings.Cut(l, "="); ok && strings.HasPrefix(k, "bssid[") {
			if m, err := parseMAC6(strings.TrimSpace(v)); err == nil {
				own[m] = true
			}
		}
	}
	want := map[string]HostapdNeighbor{}
	for _, n := range req.Neighbors {
		m, _ := parseMAC6(n.BSSID)
		if !own[m] {
			n.BSSID = m
			want[m] = n
		}
	}
	have := map[string]HostapdNeighbor{}
	if shown, err := hapdQuery(req.Device, "SHOW_NEIGHBOR"); err == nil && !strings.HasPrefix(shown, "FAIL") {
		for _, l := range strings.Split(shown, "\n") {
			f := strings.Fields(l)
			if len(f) < 3 {
				continue
			}
			m, err := parseMAC6(f[0])
			if err != nil || own[m] {
				continue
			}
			n := HostapdNeighbor{BSSID: m}
			for _, x := range f[1:] {
				if v, ok := strings.CutPrefix(x, "ssid="); ok {
					n.SSID = strings.ToLower(v)
				} else if v, ok := strings.CutPrefix(x, "nr="); ok {
					n.NR = strings.ToLower(v)
				}
			}
			have[m] = n
		}
	}
	var errs []error
	for m, n := range have {
		if w, ok := want[m]; ok && w == n {
			continue
		}
		if _, ok := want[m]; ok {
			continue // SET_NEIGHBOR replaces it
		}
		if r, err := hapdQuery(req.Device, fmt.Sprintf("REMOVE_NEIGHBOR %s ssid=%s", m, n.SSID)); err != nil || !strings.HasPrefix(r, "OK") {
			errs = append(errs, fmt.Errorf("remove neighbor %s on %s: %v %s", m, req.Device, err, strings.TrimSpace(r)))
		}
	}
	for m, n := range want {
		if h, ok := have[m]; ok && h == n {
			continue
		}
		if r, err := hapdQuery(req.Device, fmt.Sprintf("SET_NEIGHBOR %s ssid=%s nr=%s", m, n.SSID, n.NR)); err != nil || !strings.HasPrefix(r, "OK") {
			errs = append(errs, fmt.Errorf("set neighbor %s on %s: %v %s", m, req.Device, err, strings.TrimSpace(r)))
		}
	}
	return errors.Join(errs...)
}

// NeighborReport builds a neighbor report element's body as hostapd builds
// its own (hostapd_neighbor_set_own_report): the BSSID, its information
// (reachable, the same security and key scope, QoS, HT and newer, the
// mobility domain with fast roaming), the operating class, the channel and
// the PHY type. Empty when the channel has no class here.
func NeighborReport(bssid string, band string, channel, width int, standard string, fastRoaming bool) string {
	m, err := net.ParseMAC(bssid)
	if err != nil || len(m) != 6 {
		return ""
	}
	five := band == "5ghz"
	vht := five && (standard == "ac" || standard == "ax")
	he := standard == "ax"
	info := uint32(3) | 1<<2 | 1<<3 | 1<<5 | 1<<11 | 1<<8 // reachable, security, key scope, QoS, HT, delayed BA
	if vht {
		info |= 1 << 12
	}
	if he {
		info |= 1 << 14
	}
	if fastRoaming {
		info |= 1 << 10
	}
	class := operatingClass(five, channel, width)
	if class == 0 {
		return ""
	}
	phy := byte(7) // HT
	switch {
	case he:
		phy = 14
	case vht:
		phy = 9
	}
	b := append([]byte{}, m...)
	b = append(b, byte(info), byte(info>>8), byte(info>>16), byte(info>>24), class, byte(channel), phy)
	return hex.EncodeToString(b)
}

// operatingClass is the global operating class (IEEE 802.11 Annex E) of a
// channel and width.
func operatingClass(five bool, ch, width int) byte {
	if !five {
		switch {
		case ch >= 1 && ch <= 13 && width == 40 && ch <= 7:
			return 83 // secondary above, as the stage renders it
		case ch >= 1 && ch <= 13 && width == 40:
			return 84
		case ch >= 1 && ch <= 13:
			return 81
		case ch == 14:
			return 82
		}
		return 0
	}
	if width == 80 && ch >= 36 && ch <= 161 {
		return 128
	}
	// The first channel of each 40 MHz pair has its secondary above.
	pair := func(c20, above, below byte) byte {
		switch {
		case width != 40:
			return c20
		case (ch/4)%2 == 1:
			return above
		}
		return below
	}
	switch {
	case ch >= 36 && ch <= 48:
		return pair(115, 116, 117)
	case ch >= 52 && ch <= 64:
		return pair(118, 119, 120)
	case ch >= 100 && ch <= 144:
		return pair(121, 122, 123)
	case ch >= 149 && ch <= 177:
		return pair(125, 126, 127)
	}
	return 0
}
