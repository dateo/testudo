package discovery

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Scans by profile (ADR 0012): a profile is a fixed set of nmap
// arguments, never operator text; the target is an address or a network
// of at most a /16 (IPv6: a /112); progress comes from nmap's own
// --stats-every lines.

// Profile is a kind of scan.
type Profile struct {
	Name, Title, Doc string
	Args             []string
	// Root says the profile needs raw sockets: the daemon has them as
	// root, or with CAP_NET_RAW (nmap is then told --privileged). Without
	// them the scan is refused before nmap starts.
	Root bool
	// Intrusiveness is what the targets notice: "light" (who answers),
	// "moderate" (connections to common ports) or "intrusive" (probes
	// that talk to services or fingerprint the stack, which IDSs flag).
	Intrusiveness string
}

// Profiles lists the scans offered, quickest first.
var Profiles = []Profile{
	{Name: "ping", Title: "Who is there", Doc: "Host discovery only: ARP on the local link, ICMP and a few TCP probes elsewhere.", Args: []string{"-sn"}, Intrusiveness: "light"},
	{Name: "quick", Title: "Common ports", Doc: "Host discovery and the 100 most common TCP ports.", Args: []string{"--top-ports", "100"}, Intrusiveness: "moderate"},
	{Name: "services", Title: "Services", Doc: "The 100 most common TCP ports and what answers on them (versions).", Args: []string{"--top-ports", "100", "-sV", "--version-light"}, Intrusiveness: "intrusive"},
	{Name: "os", Title: "Operating systems", Doc: "Common ports, what answers on them and a guess of each host's operating system with its accuracy; needs raw sockets.", Args: []string{"--top-ports", "100", "-sV", "--version-light", "-O", "--osscan-limit"}, Root: true, Intrusiveness: "intrusive"},
	{Name: "ports", Title: "Chosen ports", Doc: "The TCP ports given, such as 22,80,443,8000-8100.", Args: nil, Intrusiveness: "moderate"},
}

// ProfileNamed returns a profile.
func ProfileNamed(name string) (Profile, bool) {
	for _, p := range Profiles {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

var portsRe = regexp.MustCompile(`^\d{1,5}(-\d{1,5})?(,\d{1,5}(-\d{1,5})?){0,63}$`)

// ScanTarget checks a target: an address, or a network no larger than a
// /16 (IPv4) or /112 (IPv6). It answers the canonical form.
func ScanTarget(t string) (string, error) {
	t = strings.TrimSpace(t)
	if a, err := netip.ParseAddr(t); err == nil {
		return a.String(), nil
	}
	p, err := netip.ParsePrefix(t)
	if err != nil {
		return "", fmt.Errorf("%q is not an address or a network", t)
	}
	p = p.Masked()
	if (p.Addr().Is4() && p.Bits() < 16) || (!p.Addr().Is4() && p.Bits() < 112) {
		return "", fmt.Errorf("%s is too large: a scan takes at most a /16 (IPv6: a /112)", p)
	}
	return p.String(), nil
}

// ScanArgs are the nmap arguments of a scan; ports only for "ports".
func ScanArgs(profile, ports, target string) ([]string, error) {
	p, ok := ProfileNamed(profile)
	if !ok {
		return nil, fmt.Errorf("no scan profile %q", profile)
	}
	args := append([]string{"-oX", "-", "--stats-every", "2s", "-T4", "--host-timeout", "90s"}, p.Args...)
	if p.Root {
		switch RawSockets() {
		case RawNone:
			return nil, ErrNoRawSockets
		case RawCapability:
			args = append(args, "--privileged")
		}
	}
	if profile == "ports" {
		ports = strings.ReplaceAll(ports, " ", "")
		if !portsRe.MatchString(ports) {
			return nil, errors.New("ports are numbers and ranges such as 22,80,443,8000-8100")
		}
		for _, part := range strings.Split(ports, ",") {
			a, b, _ := strings.Cut(part, "-")
			for _, x := range []string{a, b} {
				if n, err := strconv.Atoi(x); x != "" && (err != nil || n < 1 || n > 65535) {
					return nil, fmt.Errorf("port %s is not 1 to 65535", x)
				}
			}
		}
		args = append(args, "-p", ports)
	}
	if strings.Contains(target, ":") {
		args = append(args, "-6")
	}
	// Several networks (of an interface or a zone) go as several targets.
	return append(args, strings.Fields(target)...), nil
}

// Progress is how far a scan is, as nmap says.
type Progress struct {
	Task    string
	Percent float64
	ETA     time.Duration
}

var progressRe = regexp.MustCompile(`<taskprogress task="([^"]*)"[^>]*percent="([\d.]+)"(?:[^>]*remaining="(\d+)")?`)

// RunScan runs nmap for a checked target and profile, telling progress as
// it goes, and answers the hosts that were up. Cancelling ctx ends nmap
// and everything it started.
func RunScan(ctx context.Context, profile, ports, target string, progress func(Progress)) ([]Device, error) {
	canon, err := ScanTarget(target)
	if err != nil {
		return nil, err
	}
	if !NmapAvailable() {
		return nil, ErrNoNmap
	}
	args, err := ScanArgs(profile, ports, canon)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "nmap", args...)
	killGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(io.TeeReader(stdout, &out))
		sc.Buffer(make([]byte, 64<<10), 8<<20)
		for sc.Scan() {
			if m := progressRe.FindStringSubmatch(sc.Text()); m != nil && progress != nil {
				pct, _ := strconv.ParseFloat(m[2], 64)
				p := Progress{Task: m[1], Percent: pct}
				if m[3] != "" {
					s, _ := strconv.Atoi(m[3])
					p.ETA = time.Duration(s) * time.Second
				}
				progress(p)
			}
		}
		_, _ = io.Copy(io.Discard, stdout)
	}()
	wg.Wait()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if strings.Contains(msg, "requires root") || strings.Contains(msg, "root privileges") {
			return nil, errors.New("this profile needs raw sockets, which this node's scanner does not have")
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("nmap: %s", msg)
	}
	hosts, err := parseNmapXML(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("nmap's answer could not be read: %w", err)
	}
	sort.Slice(hosts, func(i, j int) bool { return ipLess(hosts[i].IP, hosts[j].IP) })
	for i := range hosts {
		hosts[i].Source, hosts[i].LastSeen = "nmap", time.Now()
	}
	return hosts, nil
}

// ErrNoNmap is a node without nmap.
var ErrNoNmap = errors.New("nmap is not installed on this node")
