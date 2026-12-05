package model

import (
	"reflect"
	"strings"
)

// MovedSecret is a field that kept a secret inline and whose value now
// lives in a credential (ADR 0007). The old field stays, read-only, so
// that an old configuration still loads; the migration empties it.
type MovedSecret struct {
	Kind Kind
	// Field is the JSON name of the old inline field.
	Field string
	// Credential is the JSON name of the reference that replaces it.
	Credential string
	// Type is the credential type the migration gives the value.
	Type string
	// Needed says whether an enabled object cannot work without it.
	Needed bool
	// UnlessTLS: not needed when the object's tls field is set.
	UnlessTLS bool
}

// MovedSecrets lists every inline secret that moved into a credential.
var MovedSecrets = []MovedSecret{
	{Kind: KindIntelSource, Field: "token", Credential: "credential", Type: "bearer"},
	{Kind: KindIPSRuleSource, Field: "token", Credential: "credential", Type: "bearer"},
	{Kind: KindBGPNeighbor, Field: "session_secret", Credential: "session_credential", Type: "password"},
	{Kind: KindNodeSettings, Field: "sentry_dsn", Credential: "sentry_credential", Type: "password"},
	{Kind: KindNodeSettings, Field: "guacamole_api_password", Credential: "guacamole_credential", Type: "password"},
	{Kind: KindNodeSettings, Field: "maxmind_license_key", Credential: "maxmind_credential", Type: "password"},
	{Kind: KindPPPoE, Field: "password", Credential: "credential", Type: "password"},
	{Kind: KindSNMPUser, Field: "auth_password", Credential: "auth_credential", Type: "password", Needed: true},
	{Kind: KindSNMPUser, Field: "priv_password", Credential: "priv_credential", Type: "password", Needed: true},
	{Kind: KindIPsecTunnel, Field: "psk", Credential: "credential", Type: "psk", Needed: true},
	{Kind: KindLDAPDirectory, Field: "bind_password", Credential: "credential", Type: "password", Needed: true},
	{Kind: KindRADIUSServer, Field: "secret", Credential: "credential", Type: "psk", Needed: true},
	{Kind: KindTACACSServer, Field: "secret", Credential: "credential", Type: "psk", Needed: true, UnlessTLS: true},
	{Kind: KindFenceDevice, Field: "password", Credential: "credential", Type: "password"},
	{Kind: KindCaptivePortal, Field: "smtp_password", Credential: "smtp_credential", Type: "password"},
	{Kind: KindRADIUSAcct, Field: "secret", Credential: "credential", Type: "psk", Needed: true},
	// Not moved: a Wi-Fi network had its passphrase in a credential from
	// the start; the field is where the renderer finds the value.
	{Kind: KindWiFiNetwork, Field: "passphrase", Credential: "credential", Type: "psk"},
}

// MovedSecretsOf lists the moved secrets of one kind.
func MovedSecretsOf(k Kind) []MovedSecret {
	var out []MovedSecret
	for _, m := range MovedSecrets {
		if m.Kind == k {
			out = append(out, m)
		}
	}
	return out
}

// Inline is the old field of e, for reading or emptying.
func (m MovedSecret) Inline(e Entity) *string {
	if f := fieldByJSON(e, m.Field); f.IsValid() && f.Kind() == reflect.String {
		return f.Addr().Interface().(*string)
	}
	return nil
}

// Ref is the credential reference of e.
func (m MovedSecret) Ref(e Entity) *Ref[Credential] {
	if f := fieldByJSON(e, m.Credential); f.IsValid() {
		if r, ok := f.Addr().Interface().(*Ref[Credential]); ok {
			return r
		}
	}
	return nil
}

// Wanted reports whether e, as it is configured, needs the credential.
func (m MovedSecret) Wanted(e Entity) bool {
	if !m.Needed {
		return false
	}
	if !Enabled(e) {
		return false
	}
	if f := fieldByJSON(e, "tls"); m.UnlessTLS && f.IsValid() && f.Kind() == reflect.Bool && f.Bool() {
		return false
	}
	return true
}

// Enabled reports whether e is switched on; a kind without an enabled
// field always is.
func Enabled(e Entity) bool {
	f := fieldByJSON(e, "enabled")
	return !f.IsValid() || f.Kind() != reflect.Bool || f.Bool()
}

// fieldByJSON finds a field of the entity (or of a struct embedded in it)
// by its JSON name.
func fieldByJSON(e Entity, name string) reflect.Value {
	v := reflect.ValueOf(e)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return reflect.Value{}
	}
	return findJSON(v.Elem(), name)
}

func findJSON(v reflect.Value, name string) reflect.Value {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			if r := findJSON(v.Field(i), name); r.IsValid() {
				return r
			}
			continue
		}
		if n, _, _ := strings.Cut(f.Tag.Get("json"), ","); n == name {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}
