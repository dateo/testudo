package svcstage

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/svcrender"
)

// BlocklistZone is the response policy zone for a resolver's filtering:
// each blocked domain and the names below it get the block's answer, and
// the allowed domains pass even below a blocked one (the more specific
// name wins). serial is the zone's SOA serial.
func BlocklistZone(domains []string, b *svcrender.Block, serial uint32) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "$TTL 300\n@ IN SOA localhost. hostmaster.localhost. %d 3600 600 86400 300\n@ IN NS localhost.\n", serial)
	buf.Write(blocklistBody(domains, b))
	return buf.Bytes()
}

func blocklistBody(domains []string, b *svcrender.Block) []byte {
	var buf bytes.Buffer
	answer := "."
	if b.Answer == "nodata" {
		answer = "*."
	}
	allowed := map[string]bool{}
	for _, a := range b.Allow {
		allowed[a] = true
	}
	fmt.Fprintf(&buf, "; %d domains, %s\n", len(domains), strings.Join(b.Categories, " "))
	for _, d := range domains {
		if allowed[d] {
			continue
		}
		fmt.Fprintf(&buf, "%s CNAME %s\n*.%s CNAME %s\n", d, answer, d, answer)
	}
	for _, a := range b.Allow {
		fmt.Fprintf(&buf, "%s CNAME rpz-passthru.\n*.%s CNAME rpz-passthru.\n", a, a)
	}
	return buf.Bytes()
}

// writeBlocklist puts the zone for b in place. It reports whether the
// names changed (the serial alone does not count).
func (s *Stage) writeBlocklist(b *svcrender.Block) (bool, error) {
	var domains []string
	if s.Blocked != nil {
		domains = s.Blocked(b.Categories, b.MinConfidence)
	}
	path := filepath.Join(s.RunDir, svcrender.Blocklist)
	body := blocklistBody(domains, b)
	if old, err := os.ReadFile(path); err == nil {
		// The body follows the three header lines.
		if parts := bytes.SplitN(old, []byte("\n"), 4); len(parts) == 4 && bytes.Equal(parts[3], body) {
			return false, nil
		}
	}
	if err := os.MkdirAll(s.RunDir, 0o755); err != nil {
		return false, err
	}
	zone := BlocklistZone(domains, b, uint32(time.Now().Unix()))
	if err := os.WriteFile(path+".tmp", zone, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(path+".tmp", path)
}

// RefreshBlocklist writes the filtering's zone again from the current
// records and has Unbound reload it when the names changed. It does
// nothing without filtering.
func (s *Stage) RefreshBlocklist(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.applied == nil || s.applied.Block == nil {
		return nil
	}
	changed, err := s.writeBlocklist(s.applied.Block)
	if err != nil || !changed {
		return err
	}
	return unboundControl(ctx, s.RunDir, "auth_zone_reload "+svcrender.BlocklistZone)
}
