// Package signins names the secret-store entries that decide who is
// signed in to the console (ADR 0051): sessions, and the tickets and
// grants of published services that hang on them.
//
// An entry is named by the SHA-256 of the token the browser (or phone)
// holds, never by the token: whoever reads the names cannot use them. A
// cluster entry, "<prefix><key>", is written by the leader after it
// checked the sign-in itself and counts on every member. A member entry,
// "<prefix>n<member>-<key>", is written by that member and counts there
// only.
package signins

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// The kinds of entry.
const (
	Session = "session-"
	Ticket  = "access-t-"
	Grant   = "access-g-"
)

// Prefixes are the kinds, for whoever walks them all.
var Prefixes = []string{Session, Ticket, Grant}

// Key is what names the entry of token.
func Key(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ValidKey reports whether key is one Key makes.
func ValidKey(key string) bool {
	if len(key) != 2*sha256.Size {
		return false
	}
	for _, c := range key {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Name is the entry of kind prefix for key: a cluster entry when member is
// "", else member's own.
func Name(prefix, member, key string) string {
	if member == "" {
		return prefix + key
	}
	return prefix + "n" + member + "-" + key
}

// Parse splits an entry name of kind prefix into its member ("" for a
// cluster entry) and key; ok is false for any other name, entries named
// the way they were before ADR 0051 among them.
func Parse(prefix, name string) (member, key string, ok bool) {
	rest, found := strings.CutPrefix(name, prefix)
	if !found {
		return "", "", false
	}
	if ValidKey(rest) {
		return "", rest, true
	}
	if !strings.HasPrefix(rest, "n") || len(rest) < 2*sha256.Size+3 {
		return "", "", false
	}
	key = rest[len(rest)-2*sha256.Size:]
	member, found = strings.CutSuffix(rest[1:len(rest)-len(key)], "-")
	if !found || member == "" || !ValidKey(key) {
		return "", "", false
	}
	return member, key, true
}

// Kind returns the kind of a name, or "".
func Kind(name string) string {
	for _, p := range Prefixes {
		if strings.HasPrefix(name, p) {
			return p
		}
	}
	return ""
}
