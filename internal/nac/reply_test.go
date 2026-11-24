package nac

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReplyAttrs(t *testing.T) {
	r := Reply{VLAN: 20, Session: 28800, Filter: "printing-only"}
	got := func(vendor string) string {
		var s []string
		for _, a := range r.Attrs(vendor) {
			s = append(s, a.Name+"="+a.Value)
		}
		return strings.Join(s, ";")
	}
	if g := got("voss"); g != "Tunnel-Type=VLAN;Tunnel-Medium-Type=IEEE-802;Tunnel-Private-Group-Id=20;Session-Timeout=28800;Termination-Action=RADIUS-Request;Filter-Id=printing-only" {
		t.Errorf("voss: %s", g)
	}
	if g := got("exos"); !strings.HasPrefix(g, "Extreme-Netlogin-Vlan-Tag=20;") {
		t.Errorf("exos: %s", g)
	}
	if g := got("aruba-cx"); !strings.HasSuffix(g, "Aruba-User-Role=printing-only") {
		t.Errorf("aruba-cx: %s", g)
	}
}

// TestTagsAgainstDictionaries checks every attribute every radius tag
// names, for every vendor, and every enumerated value it uses, against the
// dictionaries of Testudo's FreeRADIUS build. The dictionaries are read
// from the runtime image (they are GPL and not copied into this tree):
//
//	TESTUDO_FREERADIUS_IMAGE=testudo-freeradius-run:3.2.10-1 go test ./internal/nac -run Dictionaries
func TestTagsAgainstDictionaries(t *testing.T) {
	image := os.Getenv("TESTUDO_FREERADIUS_IMAGE")
	if image == "" {
		t.Skip("TESTUDO_FREERADIUS_IMAGE is not set")
	}
	dir := t.TempDir()
	out, err := exec.Command("sh", "-c", "docker run --rm "+image+
		" tar -C /usr/lib/testudo/freeradius/share/freeradius -cf - . | tar -C "+dir+" -xf -").CombinedOutput()
	if err != nil {
		t.Fatalf("reading the dictionaries: %v\n%s", err, out)
	}
	attrs, values := readDictionaries(t, dir)
	if len(attrs) < 1000 {
		t.Fatalf("only %d attributes read; the dictionaries were not found", len(attrs))
	}
	// The check can fail: a name that looks right but does not exist.
	if _, ok := attrs["extreme-netlogin-vlan-name"]; ok {
		t.Fatal("Extreme-Netlogin-Vlan-Name should not exist")
	}
	if !values["tunnel-type|vlan"] {
		t.Fatal("Tunnel-Type VLAN was not read")
	}
	typ := reflect.TypeOf(Reply{})
	for _, vendor := range Vendors {
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			pairs, err := ParseTag(TagFor(f, vendor))
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range pairs {
				kind, ok := attrs[strings.ToLower(p[0])]
				if !ok {
					t.Errorf("%s %s: attribute %s is in no dictionary", vendor, f.Name, p[0])
					continue
				}
				if p[1] == "{value}" || strings.Contains(p[1], "{value}") {
					continue
				}
				// A fixed value of an integer attribute must be one of its names.
				if kind == "integer" && !values[strings.ToLower(p[0])+"|"+strings.ToLower(p[1])] {
					t.Errorf("%s %s: %s has no value %s", vendor, f.Name, p[0], p[1])
				}
			}
		}
	}
}

// readDictionaries reads ATTRIBUTE and VALUE lines of every dictionary
// file: attribute name → type, and "attribute|value" names.
func readDictionaries(t *testing.T, dir string) (map[string]string, map[string]bool) {
	attrs, values := map[string]string{}, map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(dir, "dictionary*"))
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fs := strings.Fields(sc.Text())
			switch {
			case len(fs) >= 4 && fs[0] == "ATTRIBUTE":
				attrs[strings.ToLower(fs[1])] = fs[3]
			case len(fs) >= 4 && fs[0] == "VALUE":
				values[strings.ToLower(fs[1])+"|"+strings.ToLower(fs[2])] = true
			}
		}
		f.Close()
	}
	return attrs, values
}
