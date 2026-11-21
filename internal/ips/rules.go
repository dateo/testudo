// Package ips runs Suricata as the appliance's intrusion prevention: its
// configuration, the rule sources kept on the node, the datasets made from
// the intelligence records, the control socket, and the events it writes.
package ips

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Rule is one signature line, as far as the appliance needs to know it.
type Rule struct {
	Line      string // as the source wrote it, without a leading #
	Enabled   bool   // not commented out at the source
	Action    string // alert, drop, reject, pass
	SID       uint64
	Classtype string
	Msg       string
}

var (
	reSID       = regexp.MustCompile(`(?:^|[;(\s])sid\s*:\s*(\d+)\s*;`)
	reClasstype = regexp.MustCompile(`(?:^|[;(\s])classtype\s*:\s*([^;]+);`)
	reMsg       = regexp.MustCompile(`(?:^|[;(\s])msg\s*:\s*"((?:[^"\\]|\\.)*)"`)
	actions     = map[string]bool{"alert": true, "drop": true, "reject": true, "rejectsrc": true, "rejectdst": true, "rejectboth": true, "pass": true}
)

// parseRule reads a line; ok is false for comments and blank lines.
func parseRule(line string) (Rule, bool) {
	l := strings.TrimSpace(line)
	r := Rule{Enabled: true}
	if strings.HasPrefix(l, "#") {
		l = strings.TrimSpace(strings.TrimLeft(l, "#"))
		r.Enabled = false
	}
	first, _, _ := strings.Cut(l, " ")
	if !actions[first] {
		return Rule{}, false
	}
	m := reSID.FindStringSubmatch(l)
	if m == nil {
		return Rule{}, false
	}
	r.Line, r.Action = l, first
	r.SID, _ = strconv.ParseUint(m[1], 10, 64)
	if m := reClasstype.FindStringSubmatch(l); m != nil {
		r.Classtype = strings.TrimSpace(m[1])
	}
	if m := reMsg.FindStringSubmatch(l); m != nil {
		r.Msg = m[1]
	}
	return r, true
}

// ParseRules calls fn for every rule of a rules file.
func ParseRules(r io.Reader, fn func(Rule) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if rule, ok := parseRule(sc.Text()); ok {
			if err := fn(rule); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

// Selector picks rules: all, sid:<n>, classtype:<name> or msg:<prefix>.
type Selector struct {
	All       bool
	SID       uint64
	Classtype string
	MsgPrefix string
}

// ParseSelector reads a selector.
func ParseSelector(s string) (Selector, error) {
	s = strings.TrimSpace(s)
	if s == "all" {
		return Selector{All: true}, nil
	}
	key, val, ok := strings.Cut(s, ":")
	val = strings.TrimSpace(val)
	if !ok || val == "" {
		return Selector{}, fmt.Errorf("ips: %q is not all or sid:, classtype: or msg:", s)
	}
	switch key {
	case "sid":
		n, err := strconv.ParseUint(val, 10, 64)
		if err != nil || n == 0 {
			return Selector{}, fmt.Errorf("ips: %q is not a rule number", val)
		}
		return Selector{SID: n}, nil
	case "classtype":
		return Selector{Classtype: val}, nil
	case "msg":
		return Selector{MsgPrefix: val}, nil
	}
	return Selector{}, fmt.Errorf("ips: unknown selector %q", key)
}

// Matches reports whether the selector picks the rule.
func (s Selector) Matches(r Rule) bool {
	switch {
	case s.All:
		return true
	case s.SID != 0:
		return r.SID == s.SID
	case s.Classtype != "":
		return r.Classtype == s.Classtype
	case s.MsgPrefix != "":
		return strings.HasPrefix(r.Msg, s.MsgPrefix)
	}
	return false
}

func anyMatches(sels []Selector, r Rule) bool {
	for _, s := range sels {
		if s.Matches(r) {
			return true
		}
	}
	return false
}

// Policy is what the appliance changes in the sources' rules.
type Policy struct {
	// IPS is inline prevention; without it every rule only alerts.
	IPS      bool
	Disabled []Selector
	Drop     []Selector
	// Enable turns on rules the source ships commented out.
	Enable []Selector
}

// Rewrite returns the rule as the appliance runs it, and whether it runs.
func (p Policy) Rewrite(r Rule) (string, bool) {
	on := r.Enabled
	if !on && anyMatches(p.Enable, r) {
		on = true
	}
	if on && anyMatches(p.Disabled, r) {
		on = false
	}
	if !on {
		return "", false
	}
	line := r.Line
	action := r.Action
	switch {
	case !p.IPS && action != "alert" && action != "pass":
		// Detection only: nothing is dropped or rejected.
		action = "alert"
	case p.IPS && action == "alert" && anyMatches(p.Drop, r):
		action = "drop"
	}
	if action != r.Action {
		line = action + strings.TrimPrefix(line, r.Action)
	}
	return line, true
}

// Apply writes the rules of in as the policy runs them, and counts them.
func (p Policy) Apply(in io.Reader, out io.Writer) (int, error) {
	w := bufio.NewWriter(out)
	n := 0
	err := ParseRules(in, func(r Rule) error {
		if line, ok := p.Rewrite(r); ok {
			n++
			_, err := w.WriteString(line + "\n")
			return err
		}
		return nil
	})
	if err != nil {
		return n, err
	}
	return n, w.Flush()
}
