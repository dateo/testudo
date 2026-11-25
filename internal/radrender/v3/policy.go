package v3

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/radrender"
)

// policies renders policy.d/testudo: MAC normalisation, what happens when
// Testudo gives no decision (the site's fail mode, R4), the fallback table
// and the roles it hands out.
func policies(in radrender.Input) string {
	var b strings.Builder
	b.WriteString(`# Rendered by Testudo (radrender/v3).

# Testudo-MAC: the calling station as aa:bb:cc:dd:ee:ff, whatever the
# switch sends (AA-BB-..., aabb.ccdd.eeff, AABBCCDDEEFF).
testudo_mac {
	if (&Calling-Station-Id =~ /^([0-9a-f]{2})[-:.]?([0-9a-f]{2})[-:.]?([0-9a-f]{2})[-:.]?([0-9a-f]{2})[-:.]?([0-9a-f]{2})[-:.]?([0-9a-f]{2})$/i) {
		update request {
			&Testudo-MAC := "%{tolower:%{1}:%{2}:%{3}:%{4}:%{5}:%{6}}"
		}
	}
}

# Testudo-Client: the client's name as Testudo knows it (the REST body
# carries only the request's attributes).
testudo_client {
	update request {
		&Testudo-Client := "%{client:shortname}"
	}
}

`)
	// What a request gets when Testudo did not answer.
	b.WriteString("# Testudo gave no decision: the site's fail mode is " + in.FailMode + ".\ntestudo_no_decision {\n")
	switch in.FailMode {
	case radrender.FailReject:
		b.WriteString(`	update control {
		&Testudo-Decision := "reject"
		&Testudo-Reason := "Testudo could not decide"
	}
	reject
`)
	case radrender.FailNoAnswer:
		b.WriteString(`	update control {
		&Testudo-Decision := "no-answer"
		&Testudo-Reason := "Testudo could not decide"
		&Response-Packet-Type := Do-Not-Respond
	}
	handled
`)
	default:
		b.WriteString("\ttestudo_fallback\n")
	}
	b.WriteString("}\n\n")

	// During the TLS handshake a missing answer cannot be "no answer":
	// defaults trusts the chain FreeRADIUS checked itself, the others refuse.
	b.WriteString("testudo_cert_no_decision {\n")
	if in.FailMode == radrender.FailDefaults {
		b.WriteString(`	# The chain, its CRLs and OCSP were checked by FreeRADIUS.
	update config {
		&Auth-Type := Accept
	}
`)
	} else {
		b.WriteString(`	update config {
		&Auth-Type := Reject
	}
`)
	}
	b.WriteString("}\n")

	if in.FailMode != radrender.FailDefaults {
		return b.String()
	}
	b.WriteString("\n")
	b.WriteString(fallback(in.Fallback))
	for _, r := range replies(in.Fallback) {
		b.WriteString("\n")
		b.WriteString(replyPolicy(r))
	}
	return b.String()
}

// fallback renders the table FreeRADIUS answers from alone (R4).
func fallback(f radrender.Fallback) string {
	var b strings.Builder
	b.WriteString(`# The fallback table: quarantine first, then the scopes, most specific first.
testudo_fallback {
	update control {
		&Testudo-Decision := "fallback"
	}
	testudo_quarantine
`)
	if hasZoneScope(f) {
		b.WriteString(`	testudo_zones
	if (&reply:Testudo-Fallback-Zone) {
		update control {
			&Testudo-Fallback-Zone := &reply:Testudo-Fallback-Zone
		}
		update reply {
			&Testudo-Fallback-Zone !* ANY
		}
	}
`)
	}
	b.WriteString(`	if (&reply:Testudo-Fallback-Role == "quarantine") {
		update reply {
			&Testudo-Fallback-Role !* ANY
		}
		update control {
			&Testudo-Fallback := "quarantine"
		}
`)
	if f.Quarantine != nil {
		fmt.Fprintf(&b, "\t\t%s\n\t\tok\n", replyName(f.Quarantine.Role))
	} else {
		b.WriteString("\t\treject\n")
	}
	b.WriteString("\t}\n")
	for _, s := range f.Scopes {
		cond := scopeCondition(s)
		if cond == "" {
			b.WriteString("\telse {\n")
		} else {
			fmt.Fprintf(&b, "\telsif (%s) {\n", cond)
		}
		b.WriteString(indent(modeBody(s, f.Registration), 2))
		b.WriteString("\t}\n")
		if cond == "" {
			b.WriteString("}\n")
			return b.String()
		}
	}
	// No scope covers the request: network access is off for it.
	b.WriteString(`	else {
		update control {
			&Testudo-Fallback := "off"
		}
		ok
	}
}
`)
	return b.String()
}

func modeBody(s radrender.FallbackScope, registration *radrender.Reply) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# scope %s (%s)\n", s.Name, s.Mode)
	switch s.Mode {
	case "enforce":
		b.WriteString("if (&EAP-Message) {\n")
		b.WriteString("\tupdate control {\n\t\t&Testudo-Fallback := \"enforce\"\n\t}\n")
		if s.Default != nil {
			fmt.Fprintf(&b, "\t%s\n", replyName(s.Default.Role))
		}
		b.WriteString("\tok\n}\nelse {\n")
		b.WriteString("\tupdate control {\n\t\t&Testudo-Fallback := \"registration\"\n\t}\n")
		if registration != nil {
			fmt.Fprintf(&b, "\t%s\n\tok\n", replyName(registration.Role))
		} else {
			b.WriteString("\treject\n")
		}
		b.WriteString("}\n")
	case "monitor":
		b.WriteString("update control {\n\t&Testudo-Fallback := \"monitor\"\n}\n")
		if s.Default != nil {
			fmt.Fprintf(&b, "%s\n", replyName(s.Default.Role))
		}
		b.WriteString("ok\n")
	default:
		b.WriteString("update control {\n\t&Testudo-Fallback := \"off\"\n}\nok\n")
	}
	return b.String()
}

var regexMeta = regexp.MustCompile(`[\\^$.|?*+()\[\]{}/]`)

func scopeCondition(s radrender.FallbackScope) string {
	var parts []string
	or := func(xs []string) string {
		if len(xs) == 1 {
			return xs[0]
		}
		return "(" + strings.Join(xs, " || ") + ")"
	}
	if len(s.Clients) > 0 {
		var xs []string
		for _, c := range sorted(s.Clients) {
			xs = append(xs, `"%{client:shortname}" == `+quote(c))
		}
		parts = append(parts, or(xs))
	}
	if len(s.Ports) > 0 {
		var xs []string
		for _, p := range sorted(s.Ports) {
			xs = append(xs, "&NAS-Port-Id == "+quote(p))
		}
		parts = append(parts, or(xs))
	}
	if s.Zone {
		parts = append(parts, "&control:Testudo-Fallback-Zone == "+quote(s.Name))
	}
	if s.SSID != "" {
		parts = append(parts, "&Called-Station-Id =~ /:"+regexMeta.ReplaceAllStringFunc(s.SSID, func(m string) string { return `\` + m })+"$/")
	}
	return strings.Join(parts, " && ")
}

func sorted(xs []string) []string {
	out := append([]string(nil), xs...)
	sort.Strings(out)
	return out
}

func indent(s string, n int) string {
	pre := strings.Repeat("\t", n)
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if line == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(pre + line + "\n")
	}
	return b.String()
}

// replies are the distinct roles the fallback hands out.
func replies(f radrender.Fallback) []*radrender.Reply {
	seen := map[string]*radrender.Reply{}
	add := func(r *radrender.Reply) {
		if r != nil {
			seen[r.Role] = r
		}
	}
	add(f.Quarantine)
	add(f.Registration)
	for _, s := range f.Scopes {
		add(s.Default)
	}
	var out []*radrender.Reply
	for _, r := range seen {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Role < out[j].Role })
	return out
}

func replyName(role string) string { return "testudo_reply_" + name(role) }

// replyPolicy hands out a role: its attributes depend on the switch.
func replyPolicy(r *radrender.Reply) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# role %s\n%s {\n\tswitch \"%%{client:shortname}\" {\n", r.Role, replyName(r.Role))
	clients := make([]string, 0, len(r.PerClient))
	for c := range r.PerClient {
		clients = append(clients, c)
	}
	sort.Strings(clients)
	for _, c := range clients {
		attrs := r.PerClient[c]
		if len(attrs) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t\tcase %s {\n\t\t\tupdate reply {\n", quote(c))
		for _, a := range attrs {
			fmt.Fprintf(&b, "\t\t\t\t&%s += %s\n", a.Name, quote(a.Value))
		}
		b.WriteString("\t\t\t}\n\t\t}\n")
	}
	b.WriteString("\t\tcase {\n\t\t}\n\t}\n}\n")
	return b.String()
}
