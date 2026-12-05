package capture

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// CheckTCPDumpArgs is the privileged helper's check of a tcpdump command
// line before it runs it as root: only the options Start builds, a
// capture file Start names, and a filter. tcpdump has options that run
// programs (-z) or read and write other files (-r, -F, -V, -w elsewhere),
// so anything else is refused.
func CheckTCPDumpArgs(args []string) error {
	var iface, out bool
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := func() (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", a)
			}
			i++
			return args[i], nil
		}
		switch a {
		case "-n", "-U":
		case "-i":
			v, err := val()
			if err != nil {
				return err
			}
			if v == "" || strings.HasPrefix(v, "-") || strings.ContainsAny(v, "/ \t\n") || len(v) > 64 {
				return fmt.Errorf("bad interface %q", v)
			}
			iface = true
		case "-w":
			v, err := val()
			if err != nil {
				return err
			}
			base := filepath.Base(v)
			if !filepath.IsAbs(v) || filepath.Clean(v) != v || !strings.HasPrefix(base, "tcpdump-") || !strings.HasSuffix(base, ".pcap") {
				return fmt.Errorf("bad capture file %q", v)
			}
			out = true
		case "-s":
			if v, err := val(); err != nil || v != "0" {
				return errors.New("-s must be 0")
			}
		case "-Z":
			if v, err := val(); err != nil || v != "root" {
				return errors.New("-Z must be root")
			}
		case "-C":
			v, err := val()
			if err != nil {
				return err
			}
			if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 1<<20 {
				return fmt.Errorf("bad max size %q", v)
			}
		default:
			// The filter: the last argument, one BPF expression.
			if i != len(args)-1 || strings.HasPrefix(a, "-") {
				return fmt.Errorf("option %q is not allowed", a)
			}
		}
	}
	if !iface || !out {
		return errors.New("an interface (-i) and a capture file (-w) are required")
	}
	return nil
}
