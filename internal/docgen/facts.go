package docgen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The facts of the technologies (prompt 18, step 2.6): what each
// dependency is at, under which licence and where it is declared, read from
// the repository. A Technology concept names its dependency in the
// frontmatter (tech: go:<module>, vendor:<package>, deb:<package>,
// run:<binary>, build:<name> or tool:<name>; several, comma-separated, when
// they belong together) and holds the facts between <!-- facts --> and
// <!-- /facts -->, which docgen writes; the rest is written by hand. A
// technology the repository declares nowhere (a service reached over its
// API, a format) is other:<name> and has no facts.

// Fact is what the repository says about one dependency.
type Fact struct {
	Key, Name, Version, Licence, Declared, Use string
}

// Facts are every dependency of the repository, by key.
func Facts(repo string) (map[string]Fact, error) {
	out := map[string]Fact{}
	mods, err := goModules(repo)
	if err != nil {
		return nil, err
	}
	for _, f := range mods {
		out[f.Key] = f
	}
	for _, f := range vendored(repo) {
		out[f.Key] = f
	}
	for _, f := range debPackages(repo) {
		out[f.Key] = f
	}
	for _, f := range tools(repo) {
		out[f.Key] = f
	}
	for _, f := range executed(repo) {
		out[f.Key] = f
	}
	if b, err := os.ReadFile(filepath.Join(repo, "packaging/freeradius/SOURCES")); err == nil {
		if m := regexp.MustCompile(`(?m)^VERSION=(\S+)$`).FindSubmatch(b); m != nil {
			v := string(m[1])
			if r, err := os.ReadFile(filepath.Join(repo, "packaging/freeradius/REVISION")); err == nil {
				v += ", package revision " + strings.TrimSpace(string(r))
			}
			out["build:freeradius"] = Fact{Key: "build:freeradius", Name: "FreeRADIUS", Version: v, Licence: "GPL-2.0-or-later",
				Declared: "packaging/freeradius/SOURCES"}
		}
	}
	return out, nil
}

var requireRe = regexp.MustCompile(`(?m)^\t([^\s]+) (v[^\s]+)(\s*// indirect)?$`)

func goModules(repo string) ([]Fact, error) {
	b, err := os.ReadFile(filepath.Join(repo, "go.mod"))
	if err != nil {
		return nil, err
	}
	cache := os.Getenv("GOMODCACHE")
	if cache == "" {
		if out, err := exec.Command("go", "env", "GOMODCACHE").Output(); err == nil {
			cache = strings.TrimSpace(string(out))
		}
	}
	var out []Fact
	for _, m := range requireRe.FindAllStringSubmatch(string(b), -1) {
		if m[3] != "" {
			continue // indirect: in THIRD_PARTY, not a concept each
		}
		out = append(out, Fact{Key: "go:" + m[1], Name: m[1], Version: m[2], Licence: moduleLicence(cache, m[1], m[2]), Declared: "go.mod"})
	}
	return out, nil
}

// moduleLicence reads the licence file of a module in the module cache.
func moduleLicence(cache, path, version string) string {
	if cache == "" {
		return "unknown"
	}
	esc := regexp.MustCompile(`[A-Z]`).ReplaceAllStringFunc(path, func(s string) string { return "!" + strings.ToLower(s) })
	dir := filepath.Join(cache, esc+"@"+version)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "unknown"
	}
	for _, e := range ents {
		if regexp.MustCompile(`(?i)^(licen[cs]e|copying)`).MatchString(e.Name()) {
			b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
			return spdx(string(b))
		}
	}
	return "unknown"
}

func spdx(t string) string {
	if len(t) > 4000 {
		t = t[:4000]
	}
	switch {
	case strings.Contains(t, "Apache License"):
		return "Apache-2.0"
	case strings.Contains(t, "Mozilla Public License"):
		return "MPL-2.0"
	case strings.Contains(t, "Permission is hereby granted, free of charge"):
		return "MIT"
	case strings.Contains(t, "Permission to use, copy, modify, and/or distribute"), strings.Contains(t, "ISC License"):
		return "ISC"
	case strings.Contains(t, "Redistributions of source code"):
		if strings.Contains(strings.ToLower(t), "neither the name") {
			return "BSD-3-Clause"
		}
		return "BSD-2-Clause"
	}
	return "see its licence file"
}

var vendorRow = regexp.MustCompile(`(?m)^\| ([^|]+) \| ([^|]+) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|$`)

func vendored(repo string) []Fact {
	b, err := os.ReadFile(filepath.Join(repo, "internal/web/assets/vendor/README.md"))
	if err != nil {
		return nil
	}
	var out []Fact
	for _, m := range vendorRow.FindAllStringSubmatch(string(b), -1) {
		pkg := strings.TrimSpace(m[2])
		if pkg == "Package" || strings.HasPrefix(pkg, "-") {
			continue
		}
		version := strings.TrimSpace(m[3])
		if i := strings.Index(version, " "); i > 0 {
			version = version[:i]
		}
		lic := strings.TrimSpace(m[4])
		if i := strings.Index(lic, " "); i > 0 {
			lic = lic[:i]
		}
		out = append(out, Fact{Key: "vendor:" + pkg, Name: pkg, Version: version, Licence: lic,
			Declared: "internal/web/assets/vendor/README.md", Use: strings.TrimSpace(m[5])})
	}
	out = append(out, Fact{Key: "vendor:ibm-plex", Name: "IBM Plex Sans and Mono", Version: "Fontsource", Licence: "OFL-1.1",
		Declared: "internal/web/assets/fonts/LICENSE-ibm-plex.txt", Use: "the console's typefaces"})
	return out
}

var debField = regexp.MustCompile(`(?m)^(Depends|Recommends|Suggests): (.+)$`)

func debPackages(repo string) []Fact {
	var out []Fact
	for _, f := range []string{"packaging/debian/control.in", "packaging/freeradius/control.in"} {
		b, err := os.ReadFile(filepath.Join(repo, f))
		if err != nil {
			continue
		}
		for _, m := range debField.FindAllStringSubmatch(string(b), -1) {
			for _, p := range strings.Split(m[2], ",") {
				p = strings.TrimSpace(p)
				name := strings.Fields(p)
				if len(name) == 0 || strings.ContainsAny(name[0], "$@") || name[0] == "libc6" {
					continue
				}
				version := "the distribution's"
				if i := strings.Index(p, "("); i > 0 {
					version = strings.Trim(p[i:], "()")
				}
				out = append(out, Fact{Key: "deb:" + name[0], Name: name[0], Version: version, Licence: "the package's (Debian copyright file)",
					Declared: f + " (" + m[1] + ")"})
			}
		}
	}
	return out
}

func tools(repo string) []Fact {
	var out []Fact
	if b, err := os.ReadFile(filepath.Join(repo, "go.mod")); err == nil {
		if m := regexp.MustCompile(`(?m)^go (\S+)$`).FindSubmatch(b); m != nil {
			out = append(out, Fact{Key: "tool:go", Name: "Go", Version: string(m[1]), Licence: "BSD-3-Clause", Declared: "go.mod"})
		}
	}
	if b, err := os.ReadFile(filepath.Join(repo, "tests/e2e/package.json")); err == nil {
		var p struct {
			Dev map[string]string `json:"devDependencies"`
		}
		_ = json.Unmarshal(b, &p)
		names := make([]string, 0, len(p.Dev))
		for n := range p.Dev {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			out = append(out, Fact{Key: "tool:" + n, Name: n, Version: strings.TrimLeft(p.Dev[n], "^~"), Licence: "see the package",
				Declared: "tests/e2e/package.json"})
		}
	}
	if b, err := os.ReadFile(filepath.Join(repo, "scripts/docs-deps.sh")); err == nil {
		if m := regexp.MustCompile(`(?m)^commit=(\S+)$`).FindSubmatch(b); m != nil {
			out = append(out, Fact{Key: "tool:archify", Name: "Archify", Version: string(m[1])[:12], Licence: "Apache-2.0", Declared: "scripts/docs-deps.sh"})
		}
	}
	if b, err := os.ReadFile(filepath.Join(repo, "scripts/netns-tests.sh")); err == nil {
		if m := regexp.MustCompile(`echo (testudo-netns:\d+)`).FindSubmatch(b); m != nil {
			out = append(out, Fact{Key: "tool:docker", Name: "Docker", Version: "the host's; test image " + string(m[1]), Licence: "Apache-2.0",
				Declared: "scripts/netns-tests.sh"})
		}
	}
	out = append(out, Fact{Key: "tool:make", Name: "GNU Make", Version: "the host's", Licence: "GPL-3.0-or-later", Declared: "Makefile"})
	return out
}

// binDeb are the executed binaries a package of the control files ships;
// they are that package's concept. base are part of every system or of
// development only.
var binDeb = map[string]string{"nft": "nftables", "vtysh": "frr", "unbound-checkconf": "unbound", "radvd": "radvd",
	"kea-dhcp4": "kea-dhcp4-server", "kea-dhcp6": "kea-dhcp6-server", "chronyd": "chrony", "dnsmasq": "dnsmasq-base"}
var base = map[string]bool{"systemctl": true, "git": true, "go": true}

var execRe = regexp.MustCompile(`exec\.(?:LookPath|Command|CommandContext)\((?:ctx, )?"([a-z0-9._-]+)"`)

// executed are the binaries the code runs by name that no package of the
// control files ships: the host has to have them.
func executed(repo string) []Fact {
	seen := map[string]string{}
	for _, d := range []string{"internal", "cmd"} {
		_ = filepath.WalkDir(filepath.Join(repo, d), func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(p)
			for _, m := range execRe.FindAllSubmatch(b, -1) {
				bin := string(m[1])
				if _, ok := binDeb[bin]; ok || base[bin] {
					continue
				}
				rel, _ := filepath.Rel(repo, p)
				if old, ok := seen[bin]; !ok || filepath.ToSlash(rel) < old {
					seen[bin] = filepath.ToSlash(rel)
				}
			}
			return nil
		})
	}
	var out []Fact
	for bin, f := range seen {
		out = append(out, Fact{Key: "run:" + bin, Name: bin, Version: "the host's", Licence: "the distribution package's", Declared: f})
	}
	return out
}

var techKeyRe = regexp.MustCompile(`(?m)^tech: (.+)$`)
var factsRe = regexp.MustCompile(`(?s)<!-- facts -->.*?<!-- /facts -->`)

// factsBlock is the generated part of a Technology concept: one row per
// dependency it names.
func factsBlock(fs []Fact) string {
	var b strings.Builder
	b.WriteString("<!-- facts -->\n| Dependency | Version | Licence | Declared in |\n| --- | --- | --- | --- |\n")
	for _, f := range fs {
		fmt.Fprintf(&b, "| `%s` | %s | %s | `%s` |\n", f.Name, cell(f.Version), cell(f.Licence), f.Declared)
	}
	b.WriteString("\nThis table is written by `make docs` from the repository.\n<!-- /facts -->")
	return b.String()
}

// techConcepts finds the Technology concepts and the keys each names, in
// the order named.
func techConcepts(root string, cs []Concept) map[string][]string {
	out := map[string][]string{} // path -> keys
	for _, c := range cs {
		if c.Type != "Technology" {
			continue
		}
		b, _ := os.ReadFile(filepath.Join(root, c.Path))
		if m := techKeyRe.FindSubmatch(b); m != nil {
			for _, k := range strings.Split(string(m[1]), ",") {
				if k = strings.TrimSpace(k); k != "" {
					out[c.Path] = append(out[c.Path], k)
				}
			}
		}
	}
	return out
}

// conceptFacts are the facts of the keys a concept names, nil when it
// names none the repository declares.
func conceptFacts(facts map[string]Fact, keys []string) []Fact {
	var fs []Fact
	for _, k := range keys {
		if f, ok := facts[k]; ok {
			fs = append(fs, f)
		}
	}
	return fs
}

// WriteFacts writes the facts block of every Technology concept.
func WriteFacts(root string) error {
	facts, err := Facts(filepath.Join(root, ".."))
	if err != nil {
		return err
	}
	cs, err := Load(root)
	if err != nil {
		return err
	}
	for p, keys := range techConcepts(root, cs) {
		fs := conceptFacts(facts, keys)
		if fs == nil {
			continue
		}
		full := filepath.Join(root, p)
		b, _ := os.ReadFile(full)
		s := string(b)
		if !factsRe.MatchString(s) {
			continue
		}
		n := factsRe.ReplaceAllLiteralString(s, factsBlock(fs))
		if n != s {
			if err := os.WriteFile(full, []byte(n), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// factProblems: a dependency without a concept, a concept whose facts are
// not current, a concept for something that is no dependency.
func factProblems(root string, cs []Concept) ([]Problem, error) {
	facts, err := Facts(filepath.Join(root, ".."))
	if err != nil {
		return nil, err
	}
	have := techConcepts(root, cs)
	named := map[string]string{}
	var out []Problem
	paths := make([]string, 0, len(have))
	for p := range have {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for _, key := range have[p] {
			if other, ok := named[key]; ok {
				out = append(out, Problem{p, fmt.Sprintf("tech: %s is named by %s too", key, other)})
			}
			named[key] = p
			if _, ok := facts[key]; !ok && !strings.HasPrefix(key, "other:") {
				out = append(out, Problem{p, fmt.Sprintf("tech: %s is no dependency of the repository (other:<name> for one declared nowhere)", key)})
			}
		}
		fs := conceptFacts(facts, have[p])
		if fs == nil {
			continue
		}
		b, _ := os.ReadFile(filepath.Join(root, p))
		if m := factsRe.Find(b); m == nil || string(m) != factsBlock(fs) {
			out = append(out, Problem{p, "facts not current: run make docs"})
		}
	}
	keys := make([]string, 0, len(facts))
	for k := range facts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if _, ok := named[key]; !ok {
			out = append(out, Problem{"technologies", fmt.Sprintf("no Technology concept names %s (tech: %s)", facts[key].Name, key)})
		}
	}
	return out, nil
}
