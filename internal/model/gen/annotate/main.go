// Command annotate fills in the annotation tags of the model
// (docs/decisions/0031-annotations-and-permissions.md, A3) that follow from what a
// field already says, and inserts each kind's descriptor. It only adds
// what is missing; a value set by hand is never changed. What it cannot
// know (most docs, personal data beyond the obvious names, the field
// groups of the permission catalogue beyond the form's groups) it leaves
// for review: the reflection test in internal/model lists it.
//
//	go run ./internal/model/gen/annotate internal/model
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/model/schema"
)

func main() {
	dir := "internal/model"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	structs := map[string]bool{}
	for _, a := range model.Annotations() {
		structs[a.Struct] = true
	}
	kinds := map[string]model.KindInfo{}
	for _, k := range model.Kinds() {
		kinds[reflect.TypeOf(k.New()).Elem().Name()] = k
	}
	moved := map[string]string{} // kind/field -> credential field
	for _, k := range model.Kinds() {
		for _, m := range model.MovedSecretsOf(k.Kind) {
			moved[string(k.Kind)+"/"+m.Field] = m.Credential
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	changed := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, "annotations.go") {
			continue
		}
		n, err := annotateFile(f, structs, kinds, moved)
		if err != nil {
			fmt.Fprintln(os.Stderr, "annotate:", err)
			os.Exit(1)
		}
		changed += n
	}
	fmt.Printf("annotate: %d fields and descriptors changed\n", changed)
}

func annotateFile(path string, structs map[string]bool, kinds map[string]model.KindInfo, moved map[string]string) (int, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			st, ok := ts.Type.(*ast.StructType)
			if !ok || !structs[ts.Name.Name] {
				continue
			}
			kindName := ""
			if k, ok := kinds[ts.Name.Name]; ok {
				kindName = string(k.Kind)
				if addDescriptor(st, ts, gd, k) {
					n++
				}
			}
			for _, fld := range st.Fields.List {
				if fld.Tag == nil || len(fld.Names) == 0 || !fld.Names[0].IsExported() {
					continue
				}
				if annotateField(fld, kindName, moved) {
					n++
				}
			}
		}
	}
	if n == 0 {
		return 0, nil
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return 0, err
	}
	return n, os.WriteFile(path, buf.Bytes(), 0o644)
}

// ---- the kind's descriptor ----

var (
	highRisk = set("filter_rule", "nat_rule", "firewall_policy", "access_policy", "access_resource", "access_grant", "user", "role", "group",
		"api_token", "credential", "certificate", "cluster_node", "interface", "wg_tunnel", "wg_peer", "ipsec_tunnel", "identity_provider",
		"oidc_provider", "saml_provider", "ldap_directory", "fabric", "ha_pair", "nac_policy", "xdp_filter", "ips_policy")
	medium = set("static_route", "gateway", "bgp_neighbor", "ospf_area", "dhcp_server", "dns_resolver", "lb_service", "lb_backend_pool",
		"node_settings", "policy_set", "policy_set_instance", "captive_portal", "vrf", "path_policy")
	noAI    = set("credential", "api_token", "wall_display")
	actions = map[string]string{
		"credential":      "credential.use+credential.test",
		"filter_rule":     "apply",
		"nat_rule":        "apply",
		"infra_device":    "scan.start+diagnose",
		"scan_schedule":   "scan.start",
		"fence_device":    "fence",
		"nac_policy":      "nac.reauthenticate+nac.quarantine",
		"access_grant":    "session.kill",
		"policy_set":      "apply",
		"intel_source":    "export",
		"voucher_batch":   "export",
		"wg_peer":         "export",
		"cluster_node":    "diagnose",
		"lb_backend_pool": "diagnose",
	}
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func addDescriptor(st *ast.StructType, ts *ast.TypeSpec, gd *ast.GenDecl, k model.KindInfo) bool {
	for _, f := range st.Fields.List {
		if sel, ok := f.Type.(*ast.Ident); ok && sel.Name == "KindDesc" {
			return false
		}
	}
	kind := string(k.Kind)
	area, _, _ := strings.Cut(k.Menu, "/")
	risk := "low"
	switch {
	case highRisk[kind]:
		risk = "high"
	case medium[kind]:
		risk = "medium"
	}
	ai := "read+propose"
	switch {
	case noAI[kind]:
		ai = "none"
	case risk == "high":
		ai = "read"
	}
	pairs := []string{"name=" + kind, "label=" + clean(k.Title, ","), "group=" + area, "perm=" + area + "." + kind}
	if a := actions[kind]; a != "" {
		pairs = append(pairs, "actions="+a)
	}
	pairs = append(pairs, "ai="+ai, "risk="+risk)
	doc := docText(gd.Doc)
	if ts.Doc != nil {
		doc = docText(ts.Doc)
	}
	tag := "kind:" + strconv.Quote(strings.Join(pairs, ","))
	if doc != "" {
		tag += " doc:" + strconv.Quote(doc)
	}
	field := &ast.Field{Names: []*ast.Ident{ast.NewIdent("_")}, Type: ast.NewIdent("KindDesc"),
		Tag: &ast.BasicLit{Kind: token.STRING, Value: "`" + tag + "`"}}
	st.Fields.List = append([]*ast.Field{field}, st.Fields.List...)
	return true
}

// ---- a field's tags ----

var (
	personalNames = regexp.MustCompile(`^(email|e_mail|phone|mobile|display_name|full_name|first_name|last_name|given_name|family_name)$`)
	idNames       = regexp.MustCompile(`(^|_)(id|ids|index|order|priority|vlan|vlans|vid|asn|mark|table|metric|weight|version|mesh_index|sequence|slot|preference|cost|area|vni|rank|seq|port|ports|listen_port|tag|level|prefix_len|count)$`)
)

func annotateField(fld *ast.Field, kind string, moved map[string]string) bool {
	raw, err := strconv.Unquote(fld.Tag.Value)
	if err != nil {
		return false
	}
	tag := reflect.StructTag(raw)
	jsonName, _, _ := strings.Cut(tag.Get("json"), ",")
	ui, _ := schema.ParseUITag(tag.Get("ui"))
	secret := tag.Get("secret") == "true"
	var add []string
	have := func(k string) bool { _, ok := tag.Lookup(k); return ok }
	put := func(k, v string) {
		if !have(k) {
			add = append(add, k+":"+strconv.Quote(v))
		}
	}

	if !have("doc") {
		doc := docText(fld.Doc)
		if doc == "" {
			doc = docText(fld.Comment)
		}
		if doc == "" && ui.Help != "" {
			doc = sentence(ui.Help)
		}
		if doc != "" && !sameWords(doc, ui.Label) {
			put("doc", doc)
		}
	}
	if isRefExpr(fld.Type) {
		role := ui.Role
		if role == "" {
			role = "uses"
		}
		put("ref", "role="+role)
	}
	sensitive := "none"
	switch {
	case secret:
		sensitive = "secret"
	case personalNames.MatchString(jsonName):
		sensitive = "personal"
	}
	put("sensitive", sensitive)
	group := strings.ToLower(strings.TrimSpace(ui.Group))
	group = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(group, "_")
	group = strings.Trim(group, "_")
	if group == "" {
		group = "general"
	}
	put("perm", "field="+group)
	if secret {
		put("audit", "redact")
		put("ai", "none")
	} else {
		put("audit", "diff")
		put("ai", "read")
	}
	if u, f := unitFormat(fld.Type, jsonName, tag.Get("validate")); u != "" || f != "" {
		if u != "" {
			put("unit", u)
		}
		if f != "" {
			put("format", f)
		}
	}
	if ui.Widget == "readonly" {
		put("readonly", "true")
		if cred := moved[kind+"/"+jsonName]; cred != "" {
			put("deprecated", "replaced_by="+cred)
		} else if !secret {
			put("generated", "server")
		}
	}
	if len(add) == 0 {
		return false
	}
	out := strings.TrimSpace(raw) + " " + strings.Join(add, " ")
	if strings.Contains(out, "`") {
		out = strings.ReplaceAll(out, "`", "'")
	}
	fld.Tag.Value = "`" + out + "`"
	return true
}

func isRefExpr(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.IndexExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name == "Ref"
		}
	case *ast.ArrayType:
		return isRefExpr(t.Elt)
	case *ast.StarExpr:
		return isRefExpr(t.X)
	case *ast.Ident:
		return t.Name == "ObjRef"
	}
	return false
}

func typeName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.SelectorExpr:
		return typeName(t.X) + "." + t.Sel.Name
	case *ast.ArrayType:
		return "[]" + typeName(t.Elt)
	}
	return ""
}

var numeric = set("int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64")

// unitFormat says what a value measures (numbers) or how it is written
// (strings and times), from its name and validation.
func unitFormat(e ast.Expr, name, validate string) (unit, format string) {
	tn := strings.TrimPrefix(typeName(e), "[]")
	n := strings.ToLower(name)
	switch {
	case tn == "time.Time":
		return "", "datetime"
	case tn == "time.Duration":
		return "s", "duration"
	case numeric[tn]:
		switch {
		case strings.HasSuffix(n, "_ms") || strings.Contains(n, "millis"):
			return "ms", ""
		case strings.Contains(n, "second") || strings.HasSuffix(n, "_sec") || strings.HasSuffix(n, "_secs") || n == "timeout" || strings.HasSuffix(n, "_s"):
			return "s", ""
		case strings.Contains(n, "minute"):
			return "min", ""
		case strings.Contains(n, "hour"):
			return "h", ""
		case strings.HasSuffix(n, "_days") || n == "days" || strings.HasSuffix(n, "_day"):
			return "d", ""
		case strings.Contains(n, "mbps") || strings.Contains(n, "mbit"):
			return "Mbit/s", ""
		case strings.Contains(n, "kbps") || strings.Contains(n, "kbit"):
			return "kbit/s", ""
		case strings.Contains(n, "bytes") || n == "mtu" || strings.HasSuffix(n, "_mtu") || strings.HasSuffix(n, "_mb") || strings.HasSuffix(n, "_size"):
			if strings.HasSuffix(n, "_mb") {
				return "MB", ""
			}
			return "bytes", ""
		case strings.Contains(n, "percent") || strings.HasSuffix(n, "_pct") || strings.Contains(n, "ratio"):
			return "percent", ""
		case strings.Contains(n, "port"):
			return "none", "port"
		case idNames.MatchString(n):
			return "none", ""
		}
		return "count", ""
	}
	rules := map[string]bool{}
	for _, r := range strings.Split(validate, ",") {
		r, _, _ = strings.Cut(r, "=")
		rules[r] = true
	}
	switch {
	case rules["cidr"] || rules["cidrv4"] || rules["cidrv6"]:
		return "", "cidr"
	case rules["cidr_or_ip"]:
		return "", "ip-or-cidr"
	case rules["ip"] || rules["ipv4"] || rules["ipv6"]:
		return "", "ip"
	case rules["mac"]:
		return "", "mac"
	case rules["fqdn"] || rules["hostname"] || rules["hostname_rfc1123"]:
		return "", "fqdn"
	case rules["url"] || rules["http_url"]:
		return "", "url"
	case rules["email"]:
		return "", "email"
	case rules["uuid4"] || rules["uuid"]:
		return "", "uuid"
	case rules["hostorip"]:
		return "", "host"
	case rules["hostport"]:
		return "", "host-port"
	case rules["portrange"]:
		return "", "port-range"
	case rules["wgkey"]:
		return "", "wireguard-key"
	}
	return "", ""
}

// ---- docs ----

// docText turns a Go comment into one paragraph of at most two
// sentences.
func docText(g *ast.CommentGroup) string {
	if g == nil {
		return ""
	}
	t := strings.Join(strings.Fields(g.Text()), " ")
	return sentence(t)
}

func sentence(t string) string {
	t = strings.TrimSpace(strings.ReplaceAll(t, "`", "'"))
	if t == "" {
		return ""
	}
	// At most two sentences and 300 characters.
	end, count := len(t), 0
	for i := 0; i < len(t)-1; i++ {
		if t[i] == '.' && t[i+1] == ' ' {
			count++
			if count == 2 {
				end = i + 1
				break
			}
		}
	}
	t = t[:end]
	if len(t) > 300 {
		cut := strings.LastIndex(t[:300], " ")
		if cut < 100 {
			cut = 300
		}
		t = strings.TrimRight(t[:cut], ",;:") + "…"
	}
	if r := t[len(t)-1]; r != '.' && r != '?' && r != '!' && !strings.HasSuffix(t, "…") {
		t += "."
	}
	return strings.ToUpper(t[:1]) + t[1:]
}

func clean(s, drop string) string { return strings.ReplaceAll(s, drop, " ") }

// sameWords reports whether a doc only repeats the label.
func sameWords(doc, label string) bool {
	norm := func(s string) string {
		return strings.Join(strings.Fields(strings.ToLower(regexp.MustCompile(`[^A-Za-z0-9 ]+`).ReplaceAllString(s, " "))), " ")
	}
	return norm(doc) == norm(label)
}
