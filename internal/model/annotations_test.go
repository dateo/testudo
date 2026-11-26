package model

import (
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/testutil/golden"
)

// TestEveryKindHasADescriptor: the descriptor names the kind as it is
// registered, a resource of the permission catalogue, and what an AI
// feature may do with it.
func TestEveryKindHasADescriptor(t *testing.T) {
	for _, k := range Kinds() {
		d := k.Desc
		switch {
		case d.Name != string(k.Kind):
			t.Errorf("%s: descriptor name %q", k.Kind, d.Name)
		case d.Label != strings.ReplaceAll(k.Title, ",", " "):
			t.Errorf("%s: descriptor label %q, registered as %q", k.Kind, d.Label, k.Title)
		case !regexp.MustCompile(`^[a-z_]+\.[a-z0-9_]+$`).MatchString(d.Perm):
			t.Errorf("%s: descriptor perm %q is not <area>.<resource>", k.Kind, d.Perm)
		case d.AI != "none" && d.AI != "read" && d.AI != "read+propose":
			t.Errorf("%s: descriptor ai %q", k.Kind, d.AI)
		case d.Risk != "low" && d.Risk != "medium" && d.Risk != "high":
			t.Errorf("%s: descriptor risk %q", k.Kind, d.Risk)
		case d.Doc == "":
			t.Errorf("%s: descriptor has no doc", k.Kind)
		}
	}
}

var (
	secretLooking = regexp.MustCompile(`(^|_)(password|passphrase|secret|psk|private_key|api_key|token)$`)
	numericKinds  = map[reflect.Kind]bool{reflect.Int: true, reflect.Int8: true, reflect.Int16: true, reflect.Int32: true, reflect.Int64: true,
		reflect.Uint: true, reflect.Uint8: true, reflect.Uint16: true, reflect.Uint32: true, reflect.Uint64: true, reflect.Float32: true, reflect.Float64: true}
	oneOf = func(v string, xs ...string) bool {
		for _, x := range xs {
			if v == x {
				return true
			}
		}
		return false
	}
)

const docMissingFile = "../../docs/model/doc-missing.txt"

// TestEveryFieldIsAnnotated is the annotation standard's gate (ADR A3):
// every field of every kind carries the tags, a secret is marked and
// redacted, a reference names its role, a measurement its unit. A field
// without a doc is listed in docs/model/doc-missing.txt, which may only
// shrink; -update rewrites it.
func TestEveryFieldIsAnnotated(t *testing.T) {
	type decl struct{ where, label string }
	seen := map[string]bool{}
	var noDoc []string
	for _, a := range Annotations() {
		where := a.Struct + "." + a.Field
		if seen[where] {
			continue
		}
		seen[where] = true
		n, tag := a.Note, a.Tag
		json, _, _ := strings.Cut(tag.Get("json"), ",")
		secret := tag.Get("secret") == "true"
		if !oneOf(n.Sensitive, "secret", "personal", "none") {
			t.Errorf("%s: sensitive %q (secret, personal or none)", where, n.Sensitive)
		}
		if n.PermGroup == "" {
			t.Errorf("%s: no perm field group", where)
		}
		if !oneOf(n.Audit, "diff", "redact", "omit") {
			t.Errorf("%s: audit %q (diff, redact or omit)", where, n.Audit)
		}
		if !oneOf(n.AI, "read", "read,propose", "none") {
			t.Errorf("%s: ai %q (read, read,propose or none)", where, n.AI)
		}
		if secret && (n.Sensitive != "secret" || n.Audit != "redact" || n.AI != "none") {
			t.Errorf("%s: a secret must be sensitive:secret, audit:redact, ai:none", where)
		}
		if secretLooking.MatchString(json) && !a.Ref && n.Sensitive != "secret" && !strings.HasSuffix(json, "_ref") {
			t.Errorf("%s: %q looks like a secret but is not marked sensitive:secret", where, json)
		}
		if a.Ref && n.RefRole == "" {
			t.Errorf("%s: a reference without ref:\"role=...\"", where)
		}
		inner := a.Type
		for inner.Kind() == reflect.Pointer || inner.Kind() == reflect.Slice {
			inner = inner.Elem()
		}
		if numericKinds[inner.Kind()] && n.Unit == "" {
			t.Errorf("%s: a number without a unit", where)
		}
		if strings.Contains(tag.Get("ui"), "widget=readonly") && !n.Readonly {
			t.Errorf("%s: shown read-only but not readonly:\"true\"", where)
		}
		label := ""
		for _, p := range strings.Split(tag.Get("ui"), ",") {
			if v, ok := strings.CutPrefix(p, "label="); ok {
				label = v
			}
		}
		norm := func(s string) string {
			return strings.Join(strings.Fields(strings.ToLower(regexp.MustCompile(`[^A-Za-z0-9 ]+`).ReplaceAllString(s, " "))), " ")
		}
		switch {
		case n.Doc == "":
			noDoc = append(noDoc, where)
		case norm(n.Doc) == norm(label):
			t.Errorf("%s: the doc only repeats the label", where)
		}
	}
	sort.Strings(noDoc)
	if golden.Updating() {
		head := "# Model fields without a doc tag (internal/model/annotations_test.go).\n# This list may only shrink: write the doc, then remove the line.\n"
		if err := os.WriteFile(docMissingFile, []byte(head+strings.Join(noDoc, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(docMissingFile)
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			listed[l] = true
		}
	}
	missing := map[string]bool{}
	for _, w := range noDoc {
		missing[w] = true
		if !listed[w] {
			t.Errorf("%s has no doc tag: write one (or, for a field just added, run with -update after review)", w)
		}
	}
	for w := range listed {
		if !missing[w] {
			t.Errorf("docs/model/doc-missing.txt lists %s, which has a doc now (or no longer exists): remove the line", w)
		}
	}
	t.Logf("%d of %d field declarations have a doc", len(seen)-len(noDoc), len(seen))
}
