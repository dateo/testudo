package fwrender

import (
	"regexp"
	"strings"
)

// Line is one rule of the rendered table, in the order nft loads it: the
// rule base the console shows is read from the same text the kernel gets,
// so the two cannot disagree.
type Line struct {
	Chain string `json:"chain"`
	// Pos is the rule's place in its chain, from 0; the kernel keeps the
	// rules of a chain in this order.
	Pos int `json:"pos"`
	// Text is the rule without its comment.
	Text string `json:"text"`
	// Comment names who owns the rule: a bare UUID (the object it was
	// rendered from), "synproxy:<uuid>", "<kind>:<uuid>[:<part>]",
	// "<kind>: <part>", or "defaults:<part>" (the firewall defaults).
	Comment string `json:"comment"`
	// Action is the rule's verdict or what else it does: accept, drop,
	// reject, queue, dnat, snat, masquerade, redirect, log, timeout,
	// offload, synproxy, notrack; empty when it only counts.
	Action string `json:"action"`
}

// Listing is the rules of a rendered table and each chain's policy.
type Listing struct {
	Lines    []Line            `json:"lines"`
	Policies map[string]string `json:"policies"`
}

var (
	chainRe   = regexp.MustCompile(`^\s*chain (\S+) \{`)
	policyRe  = regexp.MustCompile(`\bpolicy (accept|drop);`)
	commentRe = regexp.MustCompile(`\s*comment "((?:[^"\\]|\\.)*)"\s*$`)
	quotedRe  = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	actionRe  = regexp.MustCompile(`\b(accept|drop|reject|queue|dnat|snat|masquerade|redirect|synproxy|notrack)\b`)
)

// ParseListing reads the rules of the text Assemble produces.
func ParseListing(text string) Listing {
	out := Listing{Policies: map[string]string{}}
	chain, depth, pos := "", 0, 0
	for _, raw := range strings.Split(text, "\n") {
		l := strings.TrimSpace(raw)
		switch {
		case chainRe.MatchString(raw):
			chain, depth, pos = chainRe.FindStringSubmatch(raw)[1], 1, 0
			continue
		case chain == "":
			continue
		case strings.HasSuffix(l, "{"):
			depth++
			continue
		case l == "}":
			if depth--; depth == 0 {
				chain = ""
			}
			continue
		case l == "" || strings.HasPrefix(l, "type "):
			if m := policyRe.FindStringSubmatch(l); m != nil {
				out.Policies[chain] = m[1]
			}
			continue
		}
		ln := Line{Chain: chain, Pos: pos, Text: l}
		if m := commentRe.FindStringSubmatch(l); m != nil {
			ln.Comment, ln.Text = m[1], strings.TrimSpace(l[:len(l)-len(m[0])])
		}
		switch {
		case strings.Contains(ln.Text, "ct timeout set"):
			ln.Action = "timeout"
		case strings.Contains(ln.Text, "flow add @"):
			ln.Action = "offload"
		default:
			// The verdict is the last action word; "log" alone logs.
			// Quoted strings (a log prefix, a set name) are not verdicts.
			bare := quotedRe.ReplaceAllString(ln.Text, `""`)
			if all := actionRe.FindAllString(bare, -1); len(all) > 0 {
				ln.Action = all[len(all)-1]
			} else if strings.Contains(bare, " log ") || strings.HasPrefix(bare, "log ") {
				ln.Action = "log"
			}
		}
		out.Lines = append(out.Lines, ln)
		pos++
	}
	return out
}
