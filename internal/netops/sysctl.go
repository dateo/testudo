package netops

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// OpSysctl sets one kernel setting from a short list (Op.Sysctl).
const OpSysctl OpKind = "sysctl"

// SysctlRequest is a kernel setting under /proc/sys and its value.
type SysctlRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// sysctlAllowed are the settings Testudo changes and the values they may
// take. nf_conntrack_tcp_loose: the SYN proxy needs connection tracking to
// refuse TCP connections it did not see begin. nf_conntrack_acct and
// nf_conntrack_timestamp: the kernel counts bytes and packets per
// connection, and when it began, only with them on (ADR flow counters C1).
// promote_secondaries: deleting an interface's primary IPv4 address keeps
// the other addresses of its subnet instead of deleting them with it.
var sysctlAllowed = map[string][]string{
	"net/ipv4/conf/all/promote_secondaries": {"1"},
	"net/netfilter/nf_conntrack_tcp_loose":  {"0", "1"},
	"net/netfilter/nf_conntrack_acct":       {"0", "1"},
	"net/netfilter/nf_conntrack_timestamp":  {"0", "1"},
}

func (r SysctlRequest) validate() error {
	if !slices.Contains(sysctlAllowed[r.Key], r.Value) {
		return fmt.Errorf("sysctl: %s=%s is not a setting Testudo changes", r.Key, r.Value)
	}
	return nil
}

// SetSysctl changes a kernel setting of the list. It is a mutation.
func (w *Writer) SetSysctl(key, value string) error {
	if !w.AllowWrites {
		return fmt.Errorf("sysctl: %w", ErrWritesDisabled)
	}
	r := SysctlRequest{Key: key, Value: value}
	if err := r.validate(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpSysctl, Sysctl: &r})
}

func setSysctlDirect(r SysctlRequest) error {
	if err := r.validate(); err != nil {
		return err
	}
	path := "/proc/sys/" + r.Key
	if cur, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(cur)) == r.Value {
		return nil
	}
	return os.WriteFile(path, []byte(r.Value+"\n"), 0o644)
}
