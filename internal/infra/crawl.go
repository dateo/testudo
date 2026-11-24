package infra

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"sync"
)

// Crawl is one discovery run: the devices at the seeds and, when Follow is
// set, the management addresses their neighbours name, as long as they lie
// within Networks.
type Crawl struct {
	Seeds    []string
	Networks []netip.Prefix // empty: the seeds' own networks
	Profiles []Profile
	Follow   bool
	Max      int // devices at most; 0 is 256
	// Workers polls this many devices at once (8); a seed network is
	// probed 32 addresses at a time.
	Workers int
	// Progress is told each address done, and how many are known so far.
	Progress func(done, total int, address string)

	// Known, when set, answers a device the scheduler already reads (N3):
	// the crawl takes its record and follows its neighbours instead of
	// opening a second session to it.
	Known func(address string) (Device, bool)
	// For tests: how to find a device's profile and read it.
	Probe func(ctx context.Context, address string, profiles []Profile) (Profile, error)
	Dial  func(address string, p Profile) (Walker, error)
}

// Result is what a crawl found: every device once, and for each address
// that was tried and did not answer, why.
type Result struct {
	Devices []Device          `json:"devices"`
	Failed  map[string]string `json:"failed,omitempty"`
	Asked   int               `json:"asked"`
}

// Expand turns the seeds into addresses: a network gives its hosts.
func Expand(seeds []string) ([]netip.Addr, []netip.Prefix, error) {
	var addrs []netip.Addr
	var nets []netip.Prefix
	for _, s := range seeds {
		if a, err := netip.ParseAddr(s); err == nil {
			addrs = append(addrs, a)
			nets = append(nets, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, nil, fmt.Errorf("seed %q is no address or network", s)
		}
		p = p.Masked()
		if p.Addr().Is4() && p.Bits() < 22 || p.Addr().Is6() && p.Bits() < 118 {
			return nil, nil, fmt.Errorf("seed %s is larger than a /22", p)
		}
		nets = append(nets, p)
		for a := p.Addr(); p.Contains(a); a = a.Next() {
			if p.Addr().Is4() && p.Bits() < 31 && (a == p.Addr() || !p.Contains(a.Next())) {
				continue // network and broadcast
			}
			addrs = append(addrs, a)
		}
	}
	return addrs, nets, nil
}

// Run crawls. It stops at Max devices or when the context ends, and keeps
// what it found so far.
func (c Crawl) Run(ctx context.Context) (Result, error) {
	addrs, seedNets, err := Expand(c.Seeds)
	if err != nil {
		return Result{}, err
	}
	nets := c.Networks
	if len(nets) == 0 {
		nets = seedNets
	}
	inside := func(a netip.Addr) bool {
		for _, n := range nets {
			if n.Contains(a) {
				return true
			}
		}
		return false
	}
	max := c.Max
	if max <= 0 {
		max = 256
	}
	workers := c.Workers
	if workers <= 0 {
		workers = 8
	}
	probe, dial := c.Probe, c.Dial
	if probe == nil {
		probe = Probe
	}
	if dial == nil {
		dial = Dial
	}

	var mu sync.Mutex
	res := Result{Failed: map[string]string{}}
	queued := map[netip.Addr]bool{}
	byID := map[string]int{}
	done := 0
	work := make(chan netip.Addr, 4096)
	var pending sync.WaitGroup
	enqueue := func(a netip.Addr) {
		// mu held
		if queued[a] || len(byID) >= max {
			return
		}
		queued[a] = true
		pending.Add(1)
		select {
		case work <- a:
		default: // a full queue: this address waits for a later run
			pending.Done()
		}
	}
	mu.Lock()
	for _, a := range addrs {
		enqueue(a)
	}
	mu.Unlock()

	// Probes of a seed network are mostly silence: 32 at once; polls of
	// answering devices are gentler.
	sem := make(chan struct{}, 32)
	polls := make(chan struct{}, workers)
	one := func(a netip.Addr) {
		defer pending.Done()
		addr := a.String()
		var dev Device
		var p Profile
		var err error
		known := false
		if c.Known != nil {
			dev, known = c.Known(addr)
		}
		if !known {
			p, err = probe(ctx, addr, c.Profiles)
		}
		if err == nil && !known {
			polls <- struct{}{}
			defer func() { <-polls }()
			var w Walker
			if w, err = dial(addr, p); err == nil {
				// Cisco keeps MACs per VLAN: one session per VLAN context.
				vlan := func(v int) (Walker, error) { return dial(addr, VLANProfile(p, v)) }
				dev, err = PollWith(ctx, w, addr, p.Name, PollOptions{VLAN: vlan})
				if cl, ok := w.(interface{ Close() error }); ok {
					cl.Close()
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		done++
		res.Asked++
		if c.Progress != nil {
			c.Progress(done, len(queued), addr)
		}
		if err != nil {
			// A silent address of a seed network is no news; one that a
			// neighbour named, or a single seed, is.
			res.Failed[addr] = err.Error()
			return
		}
		if _, seen := byID[dev.ID]; seen {
			return // the same device at another of its addresses
		}
		if len(byID) >= max {
			return
		}
		byID[dev.ID] = len(res.Devices)
		res.Devices = append(res.Devices, dev)
		if !c.Follow {
			return
		}
		for _, nb := range dev.Neighbors {
			for _, m := range nb.Management {
				if na, err := netip.ParseAddr(m); err == nil && inside(na) {
					enqueue(na)
				}
			}
		}
	}

	go func() {
		pending.Wait()
		close(work)
	}()
	var all sync.WaitGroup
	for a := range work {
		if ctx.Err() != nil {
			pending.Done()
			continue
		}
		sem <- struct{}{}
		all.Add(1)
		go func(a netip.Addr) {
			defer all.Done()
			defer func() { <-sem }()
			one(a)
		}(a)
	}
	all.Wait()
	// Seed-network silence is not a failure worth listing.
	for addr := range res.Failed {
		a, _ := netip.ParseAddr(addr)
		single := false
		for _, s := range addrs {
			if s == a && slices.Contains(c.Seeds, addr) {
				single = true
			}
		}
		if !single && res.Failed[addr] == ErrNoAnswer.Error() && !namedByNeighbour(res.Devices, addr) {
			delete(res.Failed, addr)
		}
	}
	sort.Slice(res.Devices, func(i, j int) bool { return res.Devices[i].Address < res.Devices[j].Address })
	return res, ctx.Err()
}

func namedByNeighbour(devs []Device, addr string) bool {
	for _, d := range devs {
		for _, nb := range d.Neighbors {
			if slices.Contains(nb.Management, addr) {
				return true
			}
		}
	}
	return false
}
