package model

import (
	"reflect"
	"strings"
	"testing"
)

// TestNoFieldHidesMeta: a kind's own field may not have the JSON or YAML
// name of a Meta field. encoding/json and YAML take the outer field, so
// the Meta field would never be written: an SNMP profile's version hid
// its revision this way, and the profile could not be updated (#46).
func TestNoFieldHidesMeta(t *testing.T) {
	meta := map[string]string{}
	mt := reflect.TypeOf(Meta{})
	for i := 0; i < mt.NumField(); i++ {
		f := mt.Field(i)
		for _, tag := range []string{"json", "yaml"} {
			if n := tagName(f, tag); n != "" {
				meta[tag+":"+n] = f.Name
			}
		}
	}
	for _, info := range Kinds() {
		et := reflect.TypeOf(info.New()).Elem()
		for i := 0; i < et.NumField(); i++ {
			f := et.Field(i)
			if f.Anonymous || !f.IsExported() {
				continue
			}
			for _, tag := range []string{"json", "yaml"} {
				if n := tagName(f, tag); n != "" && meta[tag+":"+n] != "" {
					t.Errorf("%s.%s has the %s name %q of Meta.%s and hides it", et.Name(), f.Name, tag, n, meta[tag+":"+n])
				}
			}
		}
	}
}

func tagName(f reflect.StructField, tag string) string {
	n, _, _ := strings.Cut(f.Tag.Get(tag), ",")
	if n == "-" {
		return ""
	}
	return n
}
