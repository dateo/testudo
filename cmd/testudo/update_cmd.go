package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/update"
)

// cmdUpdate is the node's updates (docs/decisions/0047-appliance-updates.md)
// through the running daemon, and the release side: keys, signatures and
// channel indexes.
func cmdUpdate(args []string) error {
	const usage = "usage: testudo update <status | check | apply [--version V] [--window] | reboot | rollback | keygen --out NAME | sign --key FILE FILE... | index --key FILE --channel C DIR> [--storage DIR]"
	if len(args) == 0 {
		return errors.New(usage)
	}
	cfg := config.Default()
	fs := flag.NewFlagSet("update "+args[0], flag.ExitOnError)
	storageDir := fs.String("storage", cfg.StorageDir, "storage directory")
	version := fs.String("version", "", "apply: the release to install (default: the newest the policy offers)")
	window := fs.Bool("window", false, "apply: install the image now and boot it in the policy's window (default: reboot at once)")
	keyFile := fs.String("key", "", "sign, index: the secret release key")
	out := fs.String("out", "", "keygen: writes NAME.key (secret, 0600) and NAME.pub")
	channel := fs.String("channel", "stable", "index: the channel")
	asJSON := fs.Bool("json", false, "status, check: print JSON")
	_ = fs.Parse(args[1:])

	daemon := func(method, path string, body, res any, long bool) error {
		c, err := dialControl(*storageDir)
		if err != nil {
			return err
		}
		if long {
			// Fetching and writing an image takes minutes.
			c.hc.Timeout = 2 * time.Hour
		}
		return c.call(method, path, body, 0, res)
	}
	switch args[0] {
	case "status":
		var st map[string]any
		if err := daemon("GET", "/api/v1/system/updates", nil, &st, false); err != nil {
			return err
		}
		return printJSONOr(st, *asJSON, printUpdateStatus)
	case "check":
		var res map[string]any
		if err := daemon("POST", "/api/v1/system/updates/check", map[string]any{}, &res, true); err != nil {
			return err
		}
		if a, ok := res["available"].(map[string]any); ok && a != nil {
			fmt.Printf("available: %v\n", a["version"])
			if n, _ := a["notes"].(string); n != "" {
				fmt.Println(n)
			}
			return nil
		}
		fmt.Println("this node runs the newest release of its channel")
		return nil
	case "apply":
		when := "now"
		if *window {
			when = "window"
		}
		if err := daemon("POST", "/api/v1/system/updates/install", map[string]any{"version": *version, "when": when}, nil, false); err != nil {
			return err
		}
		// It runs in the daemon; follow it until it is installed or failed
		// (an image install that reboots ends this command with it).
		for {
			time.Sleep(3 * time.Second)
			var st map[string]any
			if err := daemon("GET", "/api/v1/system/updates", nil, &st, false); err != nil {
				return err
			}
			s, _ := st["state"].(map[string]any)
			if s["phase"] != "installing" {
				return printJSONOr(st, *asJSON, printUpdateStatus)
			}
		}
	case "reboot":
		return daemon("POST", "/api/v1/system/updates/reboot", map[string]any{}, nil, false)
	case "rollback":
		return daemon("POST", "/api/v1/system/updates/rollback", map[string]any{}, nil, false)
	case "keygen":
		if *out == "" {
			return errors.New(usage)
		}
		sec, pub, id, err := update.GenerateKey()
		if err != nil {
			return err
		}
		if err := os.WriteFile(*out+".key", sec, 0o600); err != nil {
			return err
		}
		if err := os.WriteFile(*out+".pub", pub, 0o644); err != nil {
			return err
		}
		fmt.Printf("key %s: %s.key (keep it where releases are signed), %s.pub (goes into %s on the boxes)\n", id, *out, *out, update.KeyDir)
		return nil
	case "sign":
		sec, err := readKey(*keyFile)
		if err != nil {
			return err
		}
		if fs.NArg() == 0 {
			return errors.New(usage)
		}
		for _, f := range fs.Args() {
			if err := signFile(sec, f); err != nil {
				return err
			}
			fmt.Println("signed", f)
		}
		return nil
	case "index":
		sec, err := readKey(*keyFile)
		if err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return errors.New(usage)
		}
		return writeIndex(sec, fs.Arg(0), *channel)
	}
	return errors.New(usage)
}

func readKey(path string) ([]byte, error) {
	if path == "" {
		return nil, errors.New("update: --key names the secret release key")
	}
	return os.ReadFile(path)
}

func signFile(sec []byte, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sig, err := update.Sign(sec, b)
	if err != nil {
		return err
	}
	return os.WriteFile(path+".sig", sig, 0o644)
}

// writeIndex lists every signed release below dir in dir/<channel>/index.json
// and signs it.
func writeIndex(sec []byte, dir, channel string) error {
	ix := update.Index{Channel: channel}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "release.json" {
			return err
		}
		rd := filepath.Dir(p)
		if _, err := os.Stat(filepath.Join(rd, "SHA256SUMS.sig")); err != nil {
			fmt.Fprintf(os.Stderr, "skipped %s: its SHA256SUMS is not signed\n", rd)
			return nil
		}
		var r update.Release
		b, _ := os.ReadFile(p)
		if err := json.Unmarshal(b, &r); err != nil || !update.ValidVersion(r.Version) {
			fmt.Fprintf(os.Stderr, "skipped %s: no valid release.json\n", rd)
			return nil
		}
		rel, _ := filepath.Rel(dir, rd)
		ix.Releases = append(ix.Releases, update.IndexRelease{Version: r.Version, Path: filepath.ToSlash(rel)})
		return nil
	})
	if err != nil {
		return err
	}
	slices.SortFunc(ix.Releases, func(a, b update.IndexRelease) int { return update.Compare(a.Version, b.Version) })
	b, _ := json.MarshalIndent(ix, "", " ")
	cdir := filepath.Join(dir, channel)
	if err := os.MkdirAll(cdir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cdir, "index.json"), b, 0o644); err != nil {
		return err
	}
	if err := signFile(sec, filepath.Join(cdir, "index.json")); err != nil {
		return err
	}
	fmt.Printf("%s: %d releases\n", filepath.Join(cdir, "index.json"), len(ix.Releases))
	return nil
}

func printJSONOr(v map[string]any, asJSON bool, text func(map[string]any)) error {
	if asJSON {
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	text(v)
	return nil
}

func printUpdateStatus(v map[string]any) {
	fmt.Printf("running:   %v\n", v["running"])
	if sl, ok := v["slots"].(map[string]any); ok {
		fmt.Printf("slots:     %v (A/B: %v)\n", sl["slots"], sl["ab"])
	}
	st, _ := v["state"].(map[string]any)
	if a, ok := st["available"].(map[string]any); ok {
		fmt.Printf("available: %v (key %v)\n", a["version"], st["key_id"])
	} else if v["policy"] == true {
		fmt.Println("available: nothing newer")
	} else {
		fmt.Println("available: no update policy applies to this node")
	}
	if st["target"] != nil {
		fmt.Printf("last:      %v -> %v: %v %v\n", st["from"], st["target"], st["phase"], st["outcome"])
	}
	if e, _ := st["error"].(string); e != "" {
		fmt.Printf("error:     %s\n", e)
	}
	if b, ok := v["backups"].([]any); ok && len(b) > 0 {
		fmt.Printf("backup:    %v\n", b[0])
	}
	if w, _ := v["waiting_for"].(string); w != "" {
		fmt.Printf("waits:     %s\n", w)
	}
}
