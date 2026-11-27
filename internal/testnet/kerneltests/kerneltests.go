// Package kerneltests finds the tests that need a real kernel (network
// namespaces, nftables, the managed daemons), so scripts/netns-tests.sh
// runs every one of them and none is forgotten (docs/decisions/0027-test-architecture.md,
// T1 layer 5). A test needs a real kernel when
//
//   - its body, or a function of its package it calls, calls
//     testnet.Isolate (directly or through further functions of the
//     package);
//   - its name starts with TestNetns; or
//   - its doc comment carries the line "//testudo:netns" (for tests that
//     need the tools of the netns image rather than a namespace, such as
//     FRR's vtysh).
package kerneltests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Directive marks a test that runs in the netns image.
const Directive = "//testudo:netns"

// Test is one real-kernel test.
type Test struct {
	Pkg  string // "./internal/fwstage"
	Name string
	File string // relative to the module root
}

// Discover walks the module at root and returns its real-kernel tests,
// sorted by package and name.
func Discover(root string) ([]Test, error) {
	byDir := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "node_modules" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			byDir[filepath.Dir(path)] = append(byDir[filepath.Dir(path)], path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []Test
	for dir, files := range byDir {
		tests, err := discoverPkg(root, dir, files)
		if err != nil {
			return nil, err
		}
		out = append(out, tests...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pkg != out[j].Pkg {
			return out[i].Pkg < out[j].Pkg
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func discoverPkg(root, dir string, files []string) ([]Test, error) {
	fset := token.NewFileSet()
	type fn struct {
		decl *ast.FuncDecl
		file string
	}
	funcs := map[string]fn{}
	isolates := map[string]bool{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(fset, f, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		// Only files that are tests or helpers of tests; the package's own
		// code never calls testnet.
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Recv != nil {
				continue
			}
			funcs[fd.Name.Name] = fn{fd, f}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Isolate" {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "testnet" {
						isolates[fd.Name.Name] = true
					}
				}
				return true
			})
		}
	}
	// A function that calls one that isolates isolates too.
	for changed := true; changed; {
		changed = false
		for name, f := range funcs {
			if isolates[name] {
				continue
			}
			ast.Inspect(f.decl.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && isolates[id.Name] && id.Name != name {
						isolates[name], changed = true, true
						return false
					}
				}
				return true
			})
		}
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return nil, err
	}
	pkg := "./" + filepath.ToSlash(rel)
	var out []Test
	for name, f := range funcs {
		if !strings.HasPrefix(name, "Test") || !strings.HasSuffix(f.file, "_test.go") {
			continue
		}
		marked := false
		if f.decl.Doc != nil {
			for _, c := range f.decl.Doc.List {
				marked = marked || strings.TrimSpace(c.Text) == Directive
			}
		}
		if isolates[name] || marked || strings.HasPrefix(name, "TestNetns") {
			file, _ := filepath.Rel(root, f.file)
			out = append(out, Test{Pkg: pkg, Name: name, File: filepath.ToSlash(file)})
		}
	}
	return out, nil
}

// Pattern is the -run pattern that selects exactly tests.
func Pattern(tests []Test) string {
	seen := map[string]bool{}
	var names []string
	for _, t := range tests {
		if !seen[t.Name] {
			seen[t.Name] = true
			names = append(names, t.Name)
		}
	}
	sort.Strings(names)
	return "^(" + strings.Join(names, "|") + ")$"
}

// Packages lists the packages that hold tests, once each.
func Packages(tests []Test) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tests {
		if !seen[t.Pkg] {
			seen[t.Pkg] = true
			out = append(out, t.Pkg)
		}
	}
	sort.Strings(out)
	return out
}
