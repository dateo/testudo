package docgen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// AppendLog adds entries under the date heading of the root log.md (OKF
// §9: date groups, newest first), creating the heading or the file.
func AppendLog(root, date string, entries []string) error {
	if len(entries) == 0 {
		return nil
	}
	p := filepath.Join(root, "log.md")
	b, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(b)
	if text == "" {
		text = "# Documentation log\n"
	}
	head := "## " + date + "\n"
	lines := ""
	for _, e := range entries {
		if !strings.Contains(text, "* "+e+"\n") {
			lines += "* " + e + "\n"
		}
	}
	if lines == "" {
		return nil
	}
	if i := strings.Index(text, head); i >= 0 {
		at := i + len(head)
		text = text[:at] + lines + text[at:]
	} else if m := regexp.MustCompile(`(?m)^## `).FindStringIndex(text); m != nil {
		text = text[:m[0]] + head + lines + "\n" + text[m[0]:]
	} else {
		text = strings.TrimRight(text, "\n") + "\n\n" + head + lines
	}
	return os.WriteFile(p, []byte(text), 0o644)
}

// LogEntries turn git's name-status lines of docs/ into log entries.
func LogEntries(nameStatus string, cs []Concept) []string {
	titles := map[string]string{}
	for _, c := range cs {
		titles[c.Path] = title(c)
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(nameStatus), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		p := strings.TrimPrefix(f[len(f)-1], "docs/")
		if !strings.HasSuffix(p, ".md") || reserved(filepath.Base(p)) {
			continue
		}
		link := "[" + titles[p] + "](" + p + ")"
		if titles[p] == "" {
			link = p
		}
		switch f[0][0] {
		case 'A':
			out = append(out, "**Creation**: "+link)
		case 'M':
			out = append(out, "**Update**: "+link)
		case 'D':
			out = append(out, "**Removal**: "+p)
		case 'R':
			out = append(out, "**Move**: "+strings.TrimPrefix(f[1], "docs/")+" to "+link)
		}
	}
	return out
}
