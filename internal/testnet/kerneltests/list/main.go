// Command list prints the module's real-kernel tests for
// scripts/netns-tests.sh: "pkgs <package> ..." on the first line and
// "pattern <-run pattern>" on the second; with -v, one test a line.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/noahzmr/testudo/internal/testnet/kerneltests"
)

func main() {
	verbose := flag.Bool("v", false, "list every test with its file")
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	tests, err := kerneltests.Discover(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kerneltests:", err)
		os.Exit(1)
	}
	if *verbose {
		for _, t := range tests {
			fmt.Printf("%s %s (%s)\n", t.Pkg, t.Name, t.File)
		}
		return
	}
	fmt.Println("pkgs " + strings.Join(kerneltests.Packages(tests), " "))
	fmt.Println("pattern " + kerneltests.Pattern(tests))
}
