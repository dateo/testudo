package nac

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/noahzmr/testudo/internal/radrender"
)

// Reply is what a role puts into an Access-Accept. Each field's radius tag
// lists the attributes it becomes ("Name=Template;..."; {value} is the
// field's value); a radius_<vendor> tag replaces them for that vendor
// (dashes in vendor names become underscores). TestTagsAgainstDictionaries
// checks every attribute and value against the dictionaries of Testudo's
// own FreeRADIUS build.
type Reply struct {
	VLAN    int    `radius:"Tunnel-Type=VLAN;Tunnel-Medium-Type=IEEE-802;Tunnel-Private-Group-Id={value}" radius_exos:"Extreme-Netlogin-Vlan-Tag={value}"`
	Session int    `radius:"Session-Timeout={value};Termination-Action=RADIUS-Request"`
	Idle    int    `radius:"Idle-Timeout={value}"`
	Filter  string `radius:"Filter-Id={value}" radius_cisco:"Cisco-AVPair=ACS:CiscoSecure-Defined-ACL={value}" radius_aruba_cx:"Aruba-User-Role={value}"`
}

// Vendors are the client flavours Testudo renders for.
var Vendors = []string{"generic", "exos", "voss", "routeros", "cisco", "aruba-cx", "unifi", "hostapd"}

// TagFor is the tag a vendor reads for a field.
func TagFor(f reflect.StructField, vendor string) string {
	if t, ok := f.Tag.Lookup("radius_" + strings.ReplaceAll(vendor, "-", "_")); ok {
		return t
	}
	return f.Tag.Get("radius")
}

// ParseTag splits a radius tag into its name/template pairs.
func ParseTag(tag string) ([][2]string, error) {
	var out [][2]string
	for _, part := range strings.Split(tag, ";") {
		name, tmpl, ok := strings.Cut(part, "=")
		if !ok || name == "" || tmpl == "" {
			return nil, fmt.Errorf("radius tag %q: %q is not Name=Value", tag, part)
		}
		out = append(out, [2]string{name, tmpl})
	}
	return out, nil
}

// Attrs are the reply's attributes for a vendor, fields in order, zero
// fields left out.
func (r Reply) Attrs(vendor string) []radrender.Attr {
	var out []radrender.Attr
	v := reflect.ValueOf(r)
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fv := v.Field(i)
		if fv.IsZero() {
			continue
		}
		pairs, err := ParseTag(TagFor(t.Field(i), vendor))
		if err != nil {
			panic(err) // the tags are constants; the tests parse every one
		}
		val := fmt.Sprint(fv.Interface())
		for _, p := range pairs {
			out = append(out, radrender.Attr{Name: p[0], Value: strings.ReplaceAll(p[1], "{value}", val)})
		}
	}
	return out
}
