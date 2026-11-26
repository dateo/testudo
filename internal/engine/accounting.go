package engine

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/health"
)

// Connection accounting (ADR flow counters C1): the firewall stage switches
// nf_conntrack_acct on; when it is off anyway (no privileged side, or set
// back by hand) every session's byte and packet counts are missing, and
// Health says so with the fix.
const (
	accountingSubsystem = "conntrack-accounting"
	accountingHint      = "Testudo switches it on when it applies the firewall with the privileged side; by hand: sysctl -w net.netfilter.nf_conntrack_acct=1"
)

// accountingPath is where the kernel says whether it counts; a variable
// for the tests.
var accountingPath = "/proc/sys/net/netfilter/nf_conntrack_acct"

// accountingState reads the setting: on, off, or unknown (connection
// tracking not loaded).
func accountingState() (on, known bool) {
	b, err := os.ReadFile(accountingPath)
	if err != nil {
		return false, false
	}
	return strings.TrimSpace(string(b)) == "1", true
}

func (e *Engine) reportAccounting() {
	on, known := accountingState()
	switch {
	case !known:
		return
	case on:
		e.MarkSubsystem(accountingSubsystem, false, health.StateOK, "", "")
	default:
		e.MarkSubsystem(accountingSubsystem, false, health.StateDegraded,
			"connection accounting is off: sessions show no byte or packet counts. "+accountingHint, "")
	}
}

// watchAccounting checks the setting once a minute.
func (e *Engine) watchAccounting(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	e.reportAccounting()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			e.reportAccounting()
		}
	}
}
