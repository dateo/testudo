// Package signins names the secret-store entries that decide who is
// signed in to the console (ADR 0051): sessions, and the tickets and
// grants of published services that hang on them.
//
// An entry is named by a hash of the token the browser (or phone) holds,
// never by the token: whoever reads the names cannot use them. A cluster
// entry, "<prefix><key>", is written by the leader after it checked the
// sign-in itself and counts on every member. A member entry,
// "<prefix>n<tag>-<key>", is written by that member (tag is a hash of
// its name) and counts there only. Every name fits the secret store's 63
// characters.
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

// keyLen and tagLen are the hex digits of a key (128 bits) and of a
// member's tag (64 bits).
const (
	keyLen = 32
	tagLen = 16
)

// Key is what names the entry of token.
func Key(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])[:keyLen]
}

// Tag is what names the namespace of member; "" for the cluster's.
func Tag(member string) string {
	if member == "" {
		return ""
	}
	h := sha256.Sum256([]byte(member))
	return hex.EncodeToString(h[:])[:tagLen]
}

// ValidKey reports whether key is one Key makes.
func ValidKey(key string) bool { return isHex(key, keyLen) }

func isHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, c := range s {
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
	return prefix + "n" + Tag(member) + "-" + key
}

// Parse splits an entry name of kind prefix into the tag of its member
// ("" for a cluster entry) and its key; ok is false for any other name,
// entries named the way they were before ADR 0051 among them.
func Parse(prefix, name string) (tag, key string, ok bool) {
	rest, found := strings.CutPrefix(name, prefix)
	switch {
	case !found:
		return "", "", false
	case ValidKey(rest):
		return "", rest, true
	case len(rest) == 1+tagLen+1+keyLen && rest[0] == 'n' && rest[1+tagLen] == '-' &&
		isHex(rest[1:1+tagLen], tagLen) && ValidKey(rest[2+tagLen:]):
		return rest[1 : 1+tagLen], rest[2+tagLen:], true
	}
	return "", "", false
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
