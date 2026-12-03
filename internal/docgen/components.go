package docgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Components (prompt 18): one concept per Go package, generated from
// `go list`: the package's own doc comment (its responsibility, written in
// the code where it is kept current), its files, what it uses and what uses
// it, and the technologies it builds on.

type goPackage struct {
	ImportPath string
	Dir        string
	Doc        string
	Name       string
	GoFiles    []string
	Imports    []string
}

const module = "github.com/dateo/testudo"

// goPackages lists the repository's packages.
func goPackages(repo string) ([]goPackage, error) {
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	// Only packages of the repository: go list also finds Go code in
	// ignored directories (the fetched Archify under tests/docs).
	ls := exec.Command("git", "ls-files", "*.go")
	ls.Dir = repo
	tracked, err := ls.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	dirs := map[string]bool{}
	for _, f := range strings.Split(string(tracked), "\n") {
		if f != "" {
			dirs[path.Dir(f)] = true
		}
	}
	var ps []goPackage
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p goPackage
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		if dirs[rel(p.ImportPath)] {
			ps = append(ps, p)
		}
	}
	return ps, nil
}

func rel(importPath string) string {
	return strings.TrimPrefix(strings.TrimPrefix(importPath, module), "/")
}

// componentPath is where a package's concept lives.
func componentPath(importPath string) string { return "components/" + rel(importPath) + ".md" }

// link is a relative link from one concept to another.
func link(from, to string) string {
	r, err := filepath.Rel(filepath.Dir(from), to)
	if err != nil {
		return to
	}
	return filepath.ToSlash(r)
}

func components(root string) ([]file, error) {
	repo := filepath.Join(root, "..")
	ps, err := goPackages(repo)
	if err != nil {
		return nil, err
	}
	// Technology concepts by Go module, to link a package to what it uses.
	techOf := map[string]string{}
	if cs, err := Load(root); err == nil {
		for p, keys := range techConcepts(root, cs) {
			for _, k := range keys {
				if strings.HasPrefix(k, "go:") {
					techOf[strings.TrimPrefix(k, "go:")] = p
				}
			}
		}
	}
	mods := make([]string, 0, len(techOf))
	for m := range techOf {
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool { return len(mods[i]) > len(mods[j]) })
	ours := map[string]bool{}
	usedBy := map[string][]string{}
	for _, p := range ps {
		ours[p.ImportPath] = true
	}
	for _, p := range ps {
		for _, imp := range p.Imports {
			if ours[imp] {
				usedBy[imp] = append(usedBy[imp], p.ImportPath)
			}
		}
	}
	var fs []file
	for _, p := range ps {
		r := rel(p.ImportPath)
		me := componentPath(p.ImportPath)
		// A description is plain text: a link keeps its words.
		desc := mdLinkRe.ReplaceAllString(firstSentence(p.Doc), "$1")
		if desc == "" {
			desc = fmt.Sprintf("Package %s (%s).", p.Name, r)
		}
		var b strings.Builder
		src := [][2]string{{"package", r + "/"}}
		b.WriteString(frontmatter("Component", r, desc, "testudo:go/"+r, componentTags(r), src, "@AT@"))
		fmt.Fprintf(&b, "# %s\n\n", r)
		if strings.TrimSpace(p.Doc) != "" {
			b.WriteString("## Responsibility\n\n")
			b.WriteString(docLinks(strings.TrimSpace(p.Doc), r, me) + "[^package]\n\n")
		} else {
			b.WriteString("## Responsibility\n\nThe package has no doc comment yet; write one in its `doc.go` or first file.[^package]\n\n")
		}
		fmt.Fprintf(&b, "| | |\n| --- | --- |\n| Package | `%s` |\n| Files | %d |\n\n", p.ImportPath, len(p.GoFiles))
		var uses, ext []string
		techs := map[string]bool{}
		for _, imp := range p.Imports {
			switch {
			case ours[imp]:
				uses = append(uses, fmt.Sprintf("[%s](%s)", rel(imp), link(me, componentPath(imp))))
			case strings.Contains(strings.SplitN(imp, "/", 2)[0], "."):
				ext = append(ext, imp)
				for _, m := range mods {
					if imp == m || strings.HasPrefix(imp, m+"/") {
						techs[techOf[m]] = true
						break
					}
				}
			}
		}
		section := func(title string, items []string) {
			if len(items) == 0 {
				return
			}
			fmt.Fprintf(&b, "## %s\n\n", title)
			for _, it := range items {
				fmt.Fprintf(&b, "- %s\n", it)
			}
			b.WriteString("\n")
		}
		section("Uses", uses)
		var by []string
		for _, u := range usedBy[p.ImportPath] {
			by = append(by, fmt.Sprintf("[%s](%s)", rel(u), link(me, componentPath(u))))
		}
		sort.Strings(by)
		section("Used by", by)
		var tl []string
		for t := range techs {
			tl = append(tl, fmt.Sprintf("[%s](%s)", strings.TrimSuffix(path.Base(t), ".md"), link(me, t)))
		}
		sort.Strings(tl)
		section("Technologies", tl)
		if len(ext) > 0 && len(tl) == 0 {
			sort.Strings(ext)
			section("External imports", quoteAll(ext))
		}
		b.WriteString(strings.TrimPrefix(citations(src), "\n"))
		fmt.Fprintf(&b, "\n[^package]: The package in the repository\n")
		fs = append(fs, file{path: me, text: b.String()})
	}
	return fs, nil
}

// componentTags are a package's tags: components, go, and the directory
// it lives in (internal, cmd, ...).
func componentTags(r string) []string {
	tags := []string{"components", "go"}
	if top, _, ok := strings.Cut(r, "/"); ok && top != "go" && top != "components" {
		tags = append(tags, top)
	}
	return tags
}

func quoteAll(s []string) []string {
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = "`" + v + "`"
	}
	return out
}

var mdLinkRe = regexp.MustCompile(`\[([^\]]*)\]\([^)\s]+\)`)

// docLinks makes the relative links of a doc comment, written from the
// package's directory, work from the concept: into the bundle when they
// point into docs/, to the repository otherwise.
func docLinks(doc, pkgDir, me string) string {
	return linkRe.ReplaceAllStringFunc(doc, func(m string) string {
		target := linkRe.FindStringSubmatch(m)[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "#") {
			return m
		}
		p := path.Clean(path.Join(pkgDir, target))
		var to string
		if strings.HasPrefix(p, "docs/") {
			to = link(me, strings.TrimPrefix(p, "docs/"))
		} else {
			to = codeURL(p)
		}
		return strings.Replace(m, "("+target+")", "("+to+")", 1)
	})
}
