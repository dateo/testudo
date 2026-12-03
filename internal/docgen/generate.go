package docgen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/web"
)

// The generated concepts (prompt 18, step 2.2): written by docgen from the
// code, never by hand. Each carries generated.by process:docgen; a
// generated file docgen no longer makes is removed.

const genActor = "process:docgen"

// genDirs are the directories docgen owns, with what it makes there.
var genDirs = []string{"model", "permissions", "api", "cli", "logs", "components"}

// file is one generated concept.
type file struct {
	path string
	text string
}

func frontmatter(typ, title, desc, resource string, tags []string, sources [][2]string, at string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: %s\ntitle: %s\ndescription: %s\n", typ, yq(title), yq(oneLine(desc)))
	fmt.Fprintf(&b, "tags: [%s]\nstatus: stable\ntimestamp: %q\n", strings.Join(tagList(tags), ", "), at)
	if resource != "" {
		fmt.Fprintf(&b, "resource: %s\n", yq(resource))
	}
	if len(sources) > 0 {
		b.WriteString("sources:\n")
		for _, s := range sources {
			fmt.Fprintf(&b, "  - id: %s\n    resource: %s\n", s[0], yq(codeURL(s[1])))
		}
	}
	fmt.Fprintf(&b, "generated: { by: %s, at: %s }\n---\n\n", genActor, at)
	return b.String()
}

var tagRe = regexp.MustCompile(`[^a-z0-9]+`)

// tagList are tags as plain lowercase words joined by "-", each once.
func tagList(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.Trim(tagRe.ReplaceAllString(strings.ToLower(t), "-"), "-")
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// citations is the # Citations section of a generated concept: every
// entry of its sources, by id, with the code it links to.
func citations(sources [][2]string) string {
	var b strings.Builder
	b.WriteString("\n# Citations\n\n")
	for _, s := range sources {
		fmt.Fprintf(&b, "- `%s`: [%s](%s)\n", s[0], s[1], codeURL(s[1]))
	}
	return b.String()
}

// codeURL is where a path of the repository is read: generated concepts
// follow main, since they are written again with every change.
func codeURL(p string) string {
	if strings.Contains(p, "://") {
		return p
	}
	return "https://github.com/dateo/testudo/blob/main/" + p
}

func yq(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(oneLine(s), "|", "\\|"), "\n", " ")
}

func firstSentence(s string) string {
	s = oneLine(s)
	if m := regexp.MustCompile(`^(.+?[.!?])(\s|$)`).FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return s
}

// Generate writes every generated concept under root and removes the
// generated ones no longer made. at is the time written into them (the
// last commit, so a run changes nothing when nothing else changed).
func Generate(root, at string) error {
	fs, err := generated(root)
	if err != nil {
		return err
	}
	made := map[string]bool{}
	for _, f := range fs {
		f.text = strings.ReplaceAll(f.text, "@AT@", at)
		p := filepath.Join(root, f.path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if old, err := os.ReadFile(p); err == nil && sameButTime(string(old), f.text) {
			made[f.path] = true
			continue
		}
		if err := os.WriteFile(p, []byte(f.text), 0o644); err != nil {
			return err
		}
		made[f.path] = true
	}
	// The facts of the Technology concepts.
	if _, err := os.Stat(filepath.Join(root, "..", "go.mod")); err == nil {
		if err := WriteFacts(root); err != nil {
			return err
		}
	}
	// Remove what docgen made and makes no more.
	for _, d := range genDirs {
		_ = filepath.WalkDir(filepath.Join(root, d), func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(p, ".md") || reserved(e.Name()) {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if made[rel] {
				return nil
			}
			if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), "by: "+genActor) {
				_ = os.Remove(p)
			}
			return nil
		})
	}
	return nil
}

// generated are the concepts docgen makes, their time left open.
func generated(root string) ([]file, error) {
	var fs []file
	fs = append(fs, modelKinds()...)
	perms, err := permissions(root)
	if err != nil {
		return nil, err
	}
	fs = append(fs, perms...)
	apis, err := apiPaths(root)
	if err != nil {
		return nil, err
	}
	fs = append(fs, apis...)
	fs = append(fs, consoleRoutes(apis)...)
	fs = append(fs, logCategories()...)
	cli, err := cliCommands(root)
	if err != nil {
		return nil, err
	}
	fs = append(fs, cli...)
	comps, err := components(root)
	if err != nil {
		return nil, err
	}
	fs = append(fs, comps...)
	return fs, nil
}

var atRe = regexp.MustCompile(`(?m)^(generated: \{ by: process:docgen, at: [^}]*\}|timestamp: .*)$`)

// sameButTime reports whether two generated texts differ only in when.
func sameButTime(a, b string) bool {
	return atRe.ReplaceAllString(a, "") == atRe.ReplaceAllString(b, "")
}

// staleGenerated are the generated concepts that differ from what the code
// makes now, or are missing.
func staleGenerated(root string) ([]string, error) {
	fs, err := generated(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range fs {
		got, err := os.ReadFile(filepath.Join(root, f.path))
		if err != nil || !sameButTime(string(got), f.text) {
			out = append(out, f.path)
		}
	}
	return out, nil
}

// Now is the time written into generated concepts when no commit is known.
func Now() string { return time.Now().UTC().Format(time.RFC3339) }

// ---- model kinds ----------------------------------------------------------

func modelKinds() []file {
	byKind := map[model.Kind][]model.Annotated{}
	for _, a := range model.Annotations() {
		byKind[a.Kind] = append(byKind[a.Kind], a)
	}
	var out []file
	for _, k := range model.Kinds() {
		d := k.Desc
		var b strings.Builder
		src := [][2]string{{"model", "internal/model"}, {"schema", "internal/model/schema/openapi.json"}}
		b.WriteString(frontmatter("Data Model Kind", fmt.Sprintf("%s (%s)", k.Title, k.Kind), kindDescription(k.Title, d.Doc),
			"testudo:model/"+string(k.Kind), []string{"model", "configuration", string(k.Kind)}, src, "@AT@"))
		fmt.Fprintf(&b, "# %s\n\n%s\n\n", k.Title, oneLine(d.Doc))
		fmt.Fprintf(&b, "| | |\n| --- | --- |\n| Kind | `%s` |\n| API | [`/api/v1/%s`](../api/%s.md) |\n| Console | `%s` |\n| Scopes | %s |\n",
			k.Kind, k.Plural, apiSlug("/api/v1/"+k.Plural), k.Menu, strings.Join(k.Scopes, ", "))
		fmt.Fprintf(&b, "| Permission | [`%s`](../permissions/%s.md) |\n", d.Perm, d.Perm)
		if len(d.Actions) > 0 {
			fmt.Fprintf(&b, "| Actions | %s |\n", "`"+strings.Join(d.Actions, "`, `")+"`")
		}
		fmt.Fprintf(&b, "| AI | %s, risk %s |\n\n", orDash(d.AI), orDash(d.Risk))
		b.WriteString("# Schema\n\n| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		var refs []string
		for _, a := range byKind[k.Kind] {
			n := a.Note
			typ := typeName(a.Type)
			if a.Ref && n.RefRole != "" {
				refs = append(refs, fmt.Sprintf("`%s` (%s)", a.Path, roleWords(n.RefRole)))
			}
			if n.Unit != "" && n.Unit != "none" {
				typ += ", " + n.Unit
			}
			doc := n.Doc
			if n.Deprecated != "" {
				doc += " Deprecated: use " + n.Deprecated + "."
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s | %s |\n", a.Path, cell(typ), cell(a.Tag.Get("validate")), orDash(n.Sensitive),
				orDash(n.PermGroup), orDash(n.AI), cell(doc))
		}
		if len(refs) > 0 {
			fmt.Fprintf(&b, "\n# References\n\n%s\n", "- "+strings.Join(refs, "\n- "))
		}
		b.WriteString(citations(src))
		out = append(out, file{path: "model/" + string(k.Kind) + ".md", text: b.String()})
	}
	return out
}

// kindDescription is one sentence on a kind: what its doc's first sentence
// says, and what the concept lists.
func kindDescription(title, doc string) string {
	f := strings.TrimRight(firstSentence(doc), ".!?")
	if f == "" {
		f = title
	}
	return f + "; the kind's fields, validation, references and permissions."
}

func roleWords(role string) string {
	if r, ok := model.RefRoles[role]; ok {
		return role + ": " + r.Uses
	}
	return role
}

func typeName(t reflect.Type) string {
	s := t.String()
	s = strings.ReplaceAll(s, "model.", "")
	s = strings.ReplaceAll(s, "github.com/dateo/testudo/internal/", "")
	return s
}

func orDash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

// ---- permissions ----------------------------------------------------------

func permissions(root string) ([]file, error) {
	b, err := os.ReadFile(filepath.Join(root, "..", "internal/model/schema/perm.json"))
	if err != nil {
		return nil, err
	}
	var cat struct {
		Resources []struct {
			Resource, Kind, Label, Area, Risk string
			Actions, FieldGroups, Scopes      []string
		} `json:"resources"`
	}
	if err := json.Unmarshal(b, &cat); err != nil {
		return nil, err
	}
	var out []file
	for _, r := range cat.Resources {
		var s strings.Builder
		of, about := r.Label+" ("+r.Kind+")", fmt.Sprintf("[%s](../model/%s.md)", r.Label, r.Kind)
		if r.Kind == "" { // a resource that is no kind of the model
			of, about = r.Label, r.Label
		}
		src := [][2]string{{"catalogue", "internal/model/schema/perm.json"}, {"authz", "internal/authz/authz.go"}}
		s.WriteString(frontmatter("Permission", r.Resource, fmt.Sprintf("What a permission on %s allows: its actions, field groups and scopes.", of),
			"testudo:permission/"+r.Resource, []string{"permissions", "authorization", r.Area}, src, "@AT@"))
		fmt.Fprintf(&s, "# %s\n\nThe permission resource of %s in the area `%s`; risk %s.\n\n", r.Resource, about, r.Area, orDash(r.Risk))
		fmt.Fprintf(&s, "| | |\n| --- | --- |\n| Actions | %s |\n| Field groups | %s |\n| Scopes | %s |\n\n",
			"`"+strings.Join(r.Actions, "`, `")+"`", "`"+strings.Join(r.FieldGroups, "`, `")+"`", strings.Join(r.Scopes, ", "))
		fmt.Fprintf(&s, "# Examples\n\n```\n%s:view\n%s:update[%s]@site:<uuid>\n%s.*:write\n```\n\n", r.Resource, r.Resource, first(r.FieldGroups), r.Area)
		s.WriteString("The grammar is `<resource>:<action>[<field groups>]@<scope>`; `" + r.Area + ":read` and `" + r.Area +
			":write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).\n")
		s.WriteString(citations(src))
		out = append(out, file{path: "permissions/" + r.Resource + ".md", text: s.String()})
	}
	return out, nil
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// ---- API ------------------------------------------------------------------

// apiSlug is the concept name of a path: /api/v1/hosts/{id}/used-by is
// hosts-id-used-by.
func apiSlug(p string) string {
	p = strings.TrimPrefix(p, "/api/v1/")
	p = strings.TrimPrefix(p, "/api/")
	p = strings.Trim(p, "/")
	p = regexp.MustCompile(`[{}]`).ReplaceAllString(p, "")
	p = strings.ReplaceAll(p, "/", "-")
	if p == "" {
		return "root"
	}
	return strings.ToLower(p)
}

func apiPaths(root string) ([]file, error) {
	b, err := os.ReadFile(filepath.Join(root, "..", "internal/model/schema/openapi.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	var paths []string
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var out []file
	for _, p := range paths {
		ops := doc.Paths[p]
		var methods []string
		for m := range ops {
			if m != "parameters" && m != "summary" && m != "description" {
				methods = append(methods, m)
			}
		}
		sort.Strings(methods)
		var s strings.Builder
		var summaries []string
		type op struct {
			Summary    string `json:"summary"`
			Tags       []string
			Parameters []struct {
				Name, In, Description string
				Required              bool
			}
			Responses  map[string]struct{ Description string }
			Permission string `json:"x-permission"`
		}
		decoded := map[string]op{}
		for _, m := range methods {
			var o op
			_ = json.Unmarshal(ops[m], &o)
			decoded[m] = o
			summaries = append(summaries, strings.ToUpper(m)+" "+strings.TrimRight(firstSentence(o.Summary), ".")) // the description is one sentence
		}
		desc := strings.Join(summaries, "; ") + "."
		src := [][2]string{{"openapi", "internal/model/schema/openapi.json"}}
		s.WriteString(frontmatter("API Endpoint", p, desc, "testudo:api"+p, []string{"api", "rest"}, src, "@AT@"))
		fmt.Fprintf(&s, "# %s\n\n", p)
		for _, m := range methods {
			o := decoded[m]
			fmt.Fprintf(&s, "## %s\n\n%s\n\n", strings.ToUpper(m), oneLine(o.Summary))
			if o.Permission != "" {
				fmt.Fprintf(&s, "Needs `%s`.\n\n", o.Permission)
			}
			if len(o.Parameters) > 0 {
				s.WriteString("| Parameter | In | Required | Meaning |\n| --- | --- | --- | --- |\n")
				for _, pr := range o.Parameters {
					fmt.Fprintf(&s, "| `%s` | %s | %v | %s |\n", pr.Name, pr.In, pr.Required, cell(pr.Description))
				}
				s.WriteString("\n")
			}
			var codes []string
			for c := range o.Responses {
				codes = append(codes, c)
			}
			sort.Strings(codes)
			if len(codes) > 0 {
				s.WriteString("| Status | Meaning |\n| --- | --- |\n")
				for _, c := range codes {
					fmt.Fprintf(&s, "| %s | %s |\n", c, cell(o.Responses[c].Description))
				}
				s.WriteString("\n")
			}
		}
		out = append(out, file{path: "api/" + apiSlug(p) + ".md", text: strings.TrimRight(s.String(), "\n") + "\n" + citations(src)})
	}
	return out, nil
}

// consoleRoutes are the console's own routes (outside the configuration
// API, which openapi.json describes), from its route table with what each
// needs (D4 of the documentation audit).
func consoleRoutes(api []file) []file {
	have := map[string]bool{}
	for _, f := range api {
		have[f.path] = true
	}
	byPath := map[string][]web.RouteDoc{}
	for _, r := range web.Routes() {
		method, path, ok := strings.Cut(r.Pattern, " ")
		if !ok {
			method, path = "", r.Pattern
		}
		if path == "/api/v1/" || have["api/"+apiSlug(path)+".md"] && strings.HasPrefix(path, "/api/v1/") {
			continue
		}
		byPath[path] = append(byPath[path], web.RouteDoc{Pattern: method, Needs: r.Needs})
	}
	var paths []string
	for p := range byPath {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var out []file
	for _, p := range paths {
		slug := "console-" + apiSlug(p)
		if p == "/" {
			slug = "console-root"
		}
		var s strings.Builder
		var parts []string
		for _, r := range byPath[p] {
			m := r.Pattern
			if m == "" {
				m = "any method"
			}
			parts = append(parts, m+": needs "+r.Needs)
		}
		src := [][2]string{{"routes", "internal/web/routeneeds.go"}}
		s.WriteString(frontmatter("API Endpoint", p, "A route of the console (outside /api/v1): "+strings.Join(parts, "; ")+".",
			"testudo:console"+p, []string{"api", "console"}, src, "@AT@"))
		fmt.Fprintf(&s, "# %s\n\nA route of the console, behind its session check; not part of the versioned configuration API.\n\n| Method | Needs |\n| --- | --- |\n", p)
		for _, r := range byPath[p] {
			m := r.Pattern
			if m == "" {
				m = "any"
			}
			fmt.Fprintf(&s, "| %s | %s |\n", m, cell(r.Needs))
		}
		s.WriteString(citations(src))
		out = append(out, file{path: "api/" + slug + ".md", text: s.String()})
	}
	return out
}
