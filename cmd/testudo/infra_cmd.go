package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
)

// cmdInfra: `testudo infra record` walks network devices for test
// fixtures (N1 of docs/design/network-devices/adr-network-devices.md).
// Read only, like every poll: nothing is ever set on a device.
func cmdInfra(args []string) error {
	if len(args) == 0 || args[0] != "record" {
		return errors.New("usage: testudo infra record --address <ip>[,<ip>…] [options]   (testudo infra record -h)")
	}
	return cmdInfraRecord(args[1:])
}

func cmdInfraRecord(args []string) error {
	fs := flag.NewFlagSet("infra record", flag.ContinueOnError)
	addrs := fs.String("address", "", "device addresses, separated by commas; recorded in one run so links between them still join")
	port := fs.Int("port", 161, "SNMP port")
	version := fs.String("version", "v3", "v3 or v2c")
	user := fs.String("user", "", "SNMPv3 user")
	level := fs.String("level", "authPriv", "SNMPv3 security level: authPriv or authNoPriv")
	auth := fs.String("auth", "SHA", "authentication: SHA, SHA-224, SHA-256, SHA-384, SHA-512")
	priv := fs.String("priv", "AES", "privacy: AES, AES-192, AES-256, AES-192-C, AES-256-C (-C: Cisco's key extension)")
	sctx := fs.String("context", "", "SNMPv3 context")
	authFile := fs.String("auth-pass-file", "", "file holding the authentication password (or $TESTUDO_SNMP_AUTH_PASS)")
	privFile := fs.String("priv-pass-file", "", "file holding the privacy password (or $TESTUDO_SNMP_PRIV_PASS)")
	commFile := fs.String("community-file", "", "file holding the v2c community (or $TESTUDO_SNMP_COMMUNITY)")
	timeout := fs.Duration("timeout", 3*time.Second, "per request")
	extra := fs.String("extra", "", "more subtrees to walk, OIDs separated by commas")
	out := fs.String("out", ".", "directory for the .snmprec files")
	keepVLANs := fs.Bool("keep-vlan-names", false, "keep VLAN names (everything else that names people, places or devices is replaced)")
	raw := fs.Bool("raw", false, "do not anonymise (for a look at your own device; never commit such a file)")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "testudo infra record: walk network devices for test fixtures.\n\n"+
			"Passwords and communities are read from files or the environment, never from the command line.\n"+
			"The files are anonymised: MACs keep their vendor prefix, networks are renumbered per /24 into 10/8,\n"+
			"names, contacts, locations, serials and port descriptions are replaced. Look at a file before you\n"+
			"share it.\n\nStandard subtrees walked (plus Cisco's and Aruba's own where the device is one):\n%s\nOptions:\n", infra.RecordTables())
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *addrs == "" {
		fs.Usage()
		return errors.New("--address is required")
	}
	secret := func(file, env string) (string, error) {
		if file != "" {
			b, err := os.ReadFile(file)
			return strings.TrimRight(string(b), "\r\n"), err
		}
		return os.Getenv(env), nil
	}
	p := infra.Profile{Name: "record", Version: *version, Username: *user, SecurityLevel: *level, AuthProtocol: *auth,
		PrivProtocol: *priv, Context: *sctx, Port: *port, Timeout: *timeout, Retries: 1}
	var err error
	switch *version {
	case "v3":
		if p.AuthPassword, err = secret(*authFile, "TESTUDO_SNMP_AUTH_PASS"); err != nil {
			return err
		}
		if *level == "authPriv" {
			if p.PrivPassword, err = secret(*privFile, "TESTUDO_SNMP_PRIV_PASS"); err != nil {
				return err
			}
		}
		if p.Username == "" || p.AuthPassword == "" || (*level == "authPriv" && p.PrivPassword == "") {
			return errors.New("SNMPv3 needs --user and the passwords (files or environment)")
		}
	case "v2c":
		if p.Community, err = secret(*commFile, "TESTUDO_SNMP_COMMUNITY"); err != nil {
			return err
		}
		if p.Community == "" {
			return errors.New("SNMPv2c needs the community (a file or $TESTUDO_SNMP_COMMUNITY); there is no default")
		}
	default:
		return fmt.Errorf("--version %q: v3 or v2c", *version)
	}
	var roots []string
	for _, r := range strings.Split(*extra, ",") {
		if r = strings.TrimSpace(r); r != "" {
			roots = append(roots, r)
		}
	}
	if err := os.MkdirAll(*out, 0o750); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var recs []*infra.Recording
	for _, addr := range strings.Split(*addrs, ",") {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		fmt.Fprintf(os.Stderr, "%s: ", addr)
		var opened []infra.Walker
		rec, err := infra.Record(ctx, func(vlan int) (infra.Walker, error) {
			pp := p
			if vlan > 0 {
				pp = infra.VLANProfile(p, vlan)
			}
			w, err := infra.Dial(addr, pp)
			if err == nil {
				opened = append(opened, w)
			}
			return w, err
		}, roots, func(table string) { fmt.Fprint(os.Stderr, ".") })
		for _, w := range opened {
			if c, ok := w.(interface{ Close() error }); ok {
				c.Close()
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, " %v\n", err)
			continue
		}
		rec.Set("address", addr)
		n := 0
		for _, vs := range rec.Contexts {
			n += len(vs)
		}
		fmt.Fprintf(os.Stderr, " %d variables; %s; not present: %s\n", n, rec.Get("description"), orNone(rec.Get("missing")))
		recs = append(recs, rec)
	}
	if len(recs) == 0 {
		return errors.New("no device answered")
	}
	if !*raw {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return err
		}
		a := infra.NewAnonymiser(key)
		a.KeepVLANs = *keepVLANs
		for _, r := range recs {
			a.Recording(r)
		}
	} else {
		for _, r := range recs {
			r.Set("anonymised", "no: do not commit this file")
		}
	}
	for i, r := range recs {
		name := r.Get("device")
		if name == "" {
			name = fmt.Sprintf("device-%d", i+1)
		}
		path := filepath.Join(*out, safeFile(name)+".snmprec")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
		if err != nil {
			return err
		}
		err = r.WriteSnmprec(f)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "nothing missing"
	}
	return s
}

func safeFile(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, s)
}
