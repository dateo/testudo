package docgen

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/logstore"
)

// ---- log categories -------------------------------------------------------

// categoryDoc says, per category, what writes to it. It is written (the
// code says it in many places); the fields are read from the record type.
var categoryDoc = map[string]struct{ what, writers, retention string }{
	"traffic":  {"Packets the firewall rules logged: accepted, dropped and rejected, per rule.", "the engine from NFLOG (source `nflog`)", "14 days or 4 GiB"},
	"threat":   {"Reserved for threat detections; nothing writes it yet, since the IPS's alerts are in `alert`.", "none yet", "30 days or 1 GiB"},
	"alert":    {"Alerts of the engine: anomalies, thresholds, health and the IPS.", "the engine's alert events (source as the alert says)", "90 days or 512 MiB"},
	"system":   {"The daemon's own log lines, by the package that wrote them.", "the engine's log writer (source: the package)", "14 days or 512 MiB"},
	"audit":    {"Who changed what in the model, and every operational action and permission decision.", "the configuration store (source `config`) and the engine (source `engine`)", "365 days or 1 GiB"},
	"netdev":   {"What the network devices did: links, VLANs, MAC moves, PoE, firmware, configuration.", "infrastructure discovery (source: the device)", "90 days or 256 MiB"},
	"identity": {"Who is at which address: bindings made and ended.", "the identity map (source: RADIUS, portal, directory, WireGuard)", "90 days or 128 MiB"},
	"nac":      {"Network access decisions and the guest portal.", "FreeRADIUS through the engine (`freeradius`) and the portal (`portal`)", "the store's default"},
}

func logCategories() []file {
	var fields []string
	t := reflect.TypeOf(logstore.Record{})
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields = append(fields, fmt.Sprintf("| `%s` | %s |", name, typeName(f.Type)))
	}
	var out []file
	for _, c := range logstore.Categories {
		d := categoryDoc[c]
		var s strings.Builder
		src := [][2]string{{"store", "internal/logstore/logstore.go"}, {"writers", "internal/engine/logs.go"}}
		s.WriteString(frontmatter("Log Category", "Log category "+c, d.what, "testudo:logs/"+c, []string{"logs", c}, src, "@AT@"))
		fmt.Fprintf(&s, "# %s\n\n%s\n\n| | |\n| --- | --- |\n| Written by | %s |\n| Kept | %s |\n| Read with | Logs & monitoring › Logs, `category:%s`; `GET /api/v1/logs?category=%s` |\n\n",
			c, d.what, d.writers, d.retention, c, c)
		s.WriteString("# Schema\n\nEvery record has these fields; empty ones are left out.\n\n| Field | Type |\n| --- | --- |\n")
		s.WriteString(strings.Join(fields, "\n") + "\n")
		s.WriteString(citations(src))
		out = append(out, file{path: "logs/" + c + ".md", text: s.String()})
	}
	return out
}

// ---- CLI ------------------------------------------------------------------

var usageLine = regexp.MustCompile(`fmt\.Println\("  ([a-z][a-z-]*)((?: [^"]*?)?)\s{2,}([^"]+)"\)`)

// cliCommands reads the command's usage text (cmd/testudo/main.go), one
// concept per command with every form it lists.
func cliCommands(root string) ([]file, error) {
	b, err := os.ReadFile(filepath.Join(root, "..", "cmd/testudo/main.go"))
	if err != nil {
		return nil, err
	}
	src := string(b)
	i := strings.Index(src, "func usage()")
	if i < 0 {
		return nil, fmt.Errorf("cmd/testudo/main.go has no usage()")
	}
	src = src[i:]
	if j := strings.Index(src, "\n}\n"); j > 0 {
		src = src[:j]
	}
	type form struct{ use, doc string }
	byCmd := map[string][]form{}
	for _, m := range usageLine.FindAllStringSubmatch(src, -1) {
		byCmd[m[1]] = append(byCmd[m[1]], form{strings.TrimSpace(m[1] + m[2]), strings.TrimSpace(m[3])})
	}
	var cmds []string
	for c := range byCmd {
		cmds = append(cmds, c)
	}
	sort.Strings(cmds)
	var out []file
	for _, c := range cmds {
		fs := byCmd[c]
		var s strings.Builder
		src := [][2]string{{"usage", "cmd/testudo/main.go"}}
		s.WriteString(frontmatter("CLI Command", "testudo "+c, "The command line, testudo "+c+": "+fs[0].doc+".", "testudo:cli/"+c,
			[]string{"cli", c}, src, "@AT@"))
		fmt.Fprintf(&s, "# testudo %s\n\n| Form | What it does |\n| --- | --- |\n", c)
		for _, f := range fs {
			fmt.Fprintf(&s, "| `testudo %s` | %s |\n", cell(f.use), cell(f.doc))
		}
		ex, _, _ := strings.Cut(fs[0].use, " | ")
		fmt.Fprintf(&s, "\n# Examples\n\n```sh\ntestudo %s\n```\n", ex)
		s.WriteString(citations(src))
		out = append(out, file{path: "cli/" + c + ".md", text: s.String()})
	}
	if len(out) < 15 {
		return nil, fmt.Errorf("the usage text gave %d commands: has its form changed?", len(out))
	}
	return out, nil
}
