package kerneltests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../../.."

// Every test that needs a real kernel or the netns image's tools is found,
// so the suite runs it. A test that looks like one (it checks for root,
// for a tool only the netns image has, or makes a namespace of its own)
// but is not found fails here: mark it with //testudo:netns.
func TestEveryKernelTestIsInTheSuite(t *testing.T) {
	tests, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, k := range tests {
		found[k.Pkg+" "+k.Name] = true
	}
	if len(tests) < 50 {
		t.Fatalf("found only %d real-kernel tests", len(tests))
	}
	// The tools of the netns image (scripts/netns-image/Dockerfile).
	imageTools := []string{`"vtysh"`, `"snmpd"`, `"suricata"`, `"radiusd"`, `"kea-dhcp4"`, `"unbound"`, `"chronyd"`, `"keepalived"`, `"charon"`, `"swanctl"`, `"pppd"`, `"conntrackd"`}
	looksLikeOne := func(body string) string {
		switch {
		case strings.Contains(body, "os.Geteuid() != 0"):
			return "it needs root"
		case strings.Contains(body, "runInNamespace("):
			return "it makes a namespace of its own"
		}
		for _, tool := range imageTools {
			if strings.Contains(body, "exec.LookPath("+tool+")") {
				return "it needs " + tool
			}
		}
		return ""
	}
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		pkg := "./" + filepath.ToSlash(rel)
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !strings.HasPrefix(fd.Name.Name, "Test") || pkg == "./internal/testnet/kerneltests" {
				continue
			}
			// A test another suite runs says which (//testudo:suite <script>).
			if fd.Doc != nil && strings.Contains(fd.Doc.Text()+commentLines(fd.Doc), "testudo:suite ") {
				continue
			}
			body := string(src[fset.Position(fd.Body.Pos()).Offset:fset.Position(fd.Body.End()).Offset])
			if why := looksLikeOne(body); why != "" && !found[pkg+" "+fd.Name.Name] {
				t.Errorf("%s %s is not in the real-kernel suite although %s: call testnet.Isolate or mark it %s", pkg, fd.Name.Name, why, Directive)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPatternSelectsExactlyTheTests(t *testing.T) {
	p := Pattern([]Test{{Pkg: "./a", Name: "TestB"}, {Pkg: "./b", Name: "TestA"}, {Pkg: "./a", Name: "TestA"}})
	if p != "^(TestA|TestB)$" {
		t.Errorf("pattern %q", p)
	}
	if got := Packages([]Test{{Pkg: "./b"}, {Pkg: "./a"}, {Pkg: "./b"}}); strings.Join(got, " ") != "./a ./b" {
		t.Errorf("packages %v", got)
	}
}

func commentLines(g *ast.CommentGroup) string {
	var b strings.Builder
	for _, c := range g.List {
		b.WriteString(c.Text + "\n")
	}
	return b.String()
}
