// Command gen writes the files derived from the model: the OpenAPI document
// and the UI form description. Run it through `go generate ./internal/model`.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model/schema"
)

// timeRe are the lines of the report's frontmatter that hold its time.
var timeRe = regexp.MustCompile(`(?m)^(timestamp|generated): .*$`)

func main() {
	// go generate runs in the directory of the file holding the directive,
	// which is internal/model.
	dir := "schema"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	for name, fn := range map[string]func() ([]byte, error){
		"openapi.json":      schema.OpenAPI,
		"ui.json":           schema.UI,
		"fingerprints.json": schema.Fingerprints,
		"perm.json":         schema.Perm,
		"ai.json":           schema.AI,
		"redaction.json":    schema.RedactionTable,
	} {
		data, err := fn()
		if err != nil {
			fmt.Fprintf(os.Stderr, "gen: %s: %v\n", name, err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "gen: %v\n", err)
			os.Exit(1)
		}
	}
	// The annotation report goes beside the ADR, with the time of the last
	// commit; it is written again only when more than that time changed.
	at := time.Now().UTC().Format(time.RFC3339)
	if out, err := exec.Command("git", "log", "-1", "--format=%cI").Output(); err == nil {
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out))); err == nil {
			at = t.UTC().Format(time.RFC3339)
		}
	}
	reportPath := filepath.Join(dir, "..", "..", "..", "docs", "model", "annotation-report.md")
	report, err := schema.Report(at)
	if old, rerr := os.ReadFile(reportPath); err == nil && rerr == nil &&
		string(timeRe.ReplaceAll(old, nil)) == string(timeRe.ReplaceAll(report, nil)) {
		return
	}
	if err == nil {
		err = os.WriteFile(reportPath, report, 0o644)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen: report: %v\n", err)
		os.Exit(1)
	}
}
