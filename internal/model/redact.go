package model

import "reflect"

// Redaction from the annotation tags (docs/decisions/0031-annotations-and-permissions.md,
// A4): what leaves the model in each context, decided by a field's
// sensitive and audit tags, through structs, pointers, slices and maps at
// any depth.

// Context is where an object goes.
type Context int

const (
	// ForAPI: answers of the API and the console. Secrets are masked (a
	// client sends the mask back to keep the value).
	ForAPI Context = iota
	// ForLog: the audit log and the history. Secrets and fields with
	// audit:"redact" are masked, audit:"omit" fields left out.
	ForLog
	// ForExport: files a person downloads. Secrets are masked.
	ForExport
	// ForBackup: the backup keeps everything, secrets included.
	ForBackup
	// ForAI: what an AI feature is given. Secrets and ai:"none" fields are
	// left out, personal data unless the person it acts for may see it.
	ForAI
)

// Redact returns a copy of e as it may leave the model in context c.
// personal says whether the receiver may see personal data
// (view.personal); without it personal fields are left out in every
// context but the backup.
func Redact(e Entity, c Context, personal bool) Entity {
	if c == ForBackup {
		return Clone(e)
	}
	out := Clone(e)
	redactValue(reflect.ValueOf(out).Elem(), c, personal)
	return out
}

func redactValue(v reflect.Value, c Context, personal bool) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			redactValue(v.Elem(), c, personal)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			redactValue(v.Index(i), c, personal)
		}
	case reflect.Map:
		if v.Type().Elem().Kind() == reflect.Struct || v.Type().Elem().Kind() == reflect.Pointer {
			for _, k := range v.MapKeys() {
				e := reflect.New(v.Type().Elem()).Elem()
				e.Set(v.MapIndex(k))
				redactValue(e, c, personal)
				v.SetMapIndex(k, e)
			}
		}
	case reflect.Struct:
		t := v.Type()
		if t.PkgPath() != kindDescType.PkgPath() {
			return
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			fv := v.Field(i)
			n := NoteOf(f.Tag)
			switch action(n, f.Tag.Get("secret") == "true", c, personal) {
			case "mask":
				mask(fv)
			case "drop":
				fv.Set(reflect.Zero(f.Type))
			default:
				if !IsRef(f.Type) {
					redactValue(fv, c, personal)
				}
			}
		}
	}
}

// action decides what happens to a field: keep, mask or drop.
func action(n Note, secret bool, c Context, personal bool) string {
	secret = secret || n.Sensitive == "secret"
	switch {
	case secret && c == ForAI:
		return "drop"
	case secret:
		return "mask"
	case n.Sensitive == "personal" && !personal:
		return "drop"
	case c == ForAI && n.AI == "none":
		return "drop"
	case c == ForLog && n.Audit == "omit":
		return "drop"
	case c == ForLog && n.Audit == "redact":
		return "mask"
	}
	return "keep"
}

// mask replaces a value that is set with SecretMask (strings) or the
// zero value (anything else), so it can be told apart from an unset one
// only where it is a string.
func mask(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.String() != "" {
			v.SetString(SecretMask)
		}
	case reflect.Map:
		if v.Len() > 0 && v.Type().Elem().Kind() == reflect.String {
			m := reflect.MakeMap(v.Type())
			for _, k := range v.MapKeys() {
				m.SetMapIndex(k, reflect.ValueOf(SecretMask).Convert(v.Type().Elem()))
			}
			v.Set(m)
			return
		}
		fallthrough
	default:
		v.Set(reflect.Zero(v.Type()))
	}
}
