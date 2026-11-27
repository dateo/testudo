// Command docgen keeps docs/ a valid OKF bundle (internal/docgen):
//
//	docgen generate         write the generated concepts and every index.md
//	docgen index            write every index.md
//	docgen check            report what is wrong; exit 1 if anything is
//	docgen log -since REF   add the concepts changed since REF to log.md
//	docgen eval [-v]        run the evaluation set; -v lists every miss
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/docgen"
)

func main() {
	root := "docs"
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: docgen index | check | log -since REF")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "index":
		must(docgen.WriteIndexes(root))
	case "generate":
		// The time of the last commit: a run changes nothing when nothing
		// else did.
		at := docgen.Now()
		if out, err := exec.Command("git", "log", "-1", "--format=%cI").Output(); err == nil && len(out) > 10 {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out))); err == nil {
				at = t.UTC().Format(time.RFC3339)
			}
		}
		must(docgen.Generate(root, at))
		must(docgen.WriteIndexes(root))
	case "check":
		ps, err := docgen.Check(root)
		must(err)
		for _, p := range ps {
			fmt.Println(p)
		}
		if len(ps) > 0 {
			fmt.Fprintf(os.Stderr, "docs-check: %d problems\n", len(ps))
			os.Exit(1)
		}
		fmt.Println("docs-check: ok")
	case "eval":
		cs, err := docgen.Load(root)
		must(err)
		qs, err := docgen.LoadEval(root)
		must(err)
		r := docgen.RunEval(cs, qs)
		fmt.Printf("doc-eval: %d of %d questions find a concept in the top %d (%.1f %%)\n", r.Found, r.Questions, docgen.EvalTopK, 100*r.Recall())
		if len(os.Args) > 2 && os.Args[2] == "-v" {
			for _, m := range r.Misses {
				fmt.Println("  miss", m)
			}
		}
	case "log":
		fs := flag.NewFlagSet("log", flag.ExitOnError)
		since := fs.String("since", "origin/main", "the git ref the changes are counted from")
		_ = fs.Parse(os.Args[2:])
		out, err := exec.Command("git", "diff", "--name-status", "-M", *since, "--", root).Output()
		must(err)
		cs, err := docgen.Load(root)
		must(err)
		must(docgen.AppendLog(root, time.Now().UTC().Format("2006-01-02"), docgen.LogEntries(string(out), cs)))
	default:
		fmt.Fprintln(os.Stderr, "unknown command", os.Args[1])
		os.Exit(2)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "docgen:", err)
		os.Exit(1)
	}
}
