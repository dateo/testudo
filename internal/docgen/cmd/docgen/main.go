// Command docgen keeps docs/ a valid OKF bundle (internal/docgen):
//
//	docgen index            write every index.md
//	docgen check            report what is wrong; exit 1 if anything is
//	docgen log -since REF   add the concepts changed since REF to log.md
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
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
