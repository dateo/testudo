// Package portal is the logic of the captive portal that does not depend
// on the console: voucher codes made from a key, attempt limits against
// guessing, and the one-time codes of self-registration.
package portal

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
	"time"
)

// codeEnc leaves out the letters and digits that are read for each other
// (I and 1, O and 0).
var codeEnc = base32.NewEncoding("ABCDEFGHJKLMNPQRSTUVWXYZ23456789").WithPadding(base32.NoPadding)

// Voucher is the code of batch's voucher number i: ten characters from an
// HMAC of the cluster's key, written XXXXX-XXXXX. Nobody without the key
// can make or guess one.
func Voucher(key []byte, batch string, i int) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(batch))
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(i))
	m.Write(n[:])
	c := codeEnc.EncodeToString(m.Sum(nil))[:10]
	return c[:5] + "-" + c[5:]
}

// NormalizeCode is a code as typed, in the form Voucher writes it.
func NormalizeCode(code string) string {
	c := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	if len(c) != 10 {
		return ""
	}
	return c[:5] + "-" + c[5:]
}

// FindVoucher returns the number of code in batch, or -1.
func FindVoucher(key []byte, batch string, count int, code string) int {
	code = NormalizeCode(code)
	if code == "" {
		return -1
	}
	found := -1
	for i := range count {
		// Every code is compared, so the time taken tells nothing.
		if subtle.ConstantTimeCompare([]byte(Voucher(key, batch, i)), []byte(code)) == 1 {
			found = i
		}
	}
	return found
}

// Limiter allows a few attempts per address in a window.
type Limiter struct {
	Max    int
	Window time.Duration

	mu    sync.Mutex
	tries map[string][]time.Time
}

// Allow records an attempt of who and reports whether it may go ahead.
func (l *Limiter) Allow(who string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.tries == nil || len(l.tries) > 100000 {
		l.tries = map[string][]time.Time{}
	}
	keep := l.tries[who][:0]
	for _, t := range l.tries[who] {
		if now.Sub(t) < l.Window {
			keep = append(keep, t)
		}
	}
	if len(keep) >= l.Max {
		l.tries[who] = keep
		return false
	}
	l.tries[who] = append(keep, now)
	return true
}

// Pending holds the codes sent to email addresses that register, each good
// for a while and once.
type Pending struct {
	TTL time.Duration

	mu    sync.Mutex
	codes map[string]pending // by address
}

type pending struct {
	email, code string
	at          time.Time
}

// New makes a six-digit code for email, asked from addr.
func (p *Pending) New(addr, email string, now time.Time) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	code := fmt.Sprintf("%06d", binary.BigEndian.Uint32(b[:])%1000000)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.codes == nil || len(p.codes) > 10000 {
		p.codes = map[string]pending{}
	}
	p.codes[addr] = pending{email: email, code: code, at: now}
	return code
}

// Take returns the email address whose code addr typed, once.
func (p *Pending) Take(addr, code string, now time.Time) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, ok := p.codes[addr]
	if !ok || now.Sub(c.at) > p.TTL || subtle.ConstantTimeCompare([]byte(c.code), []byte(strings.TrimSpace(code))) != 1 {
		return "", false
	}
	delete(p.codes, addr)
	return c.email, true
}

// DomainAllowed reports whether email is of one of domains (a leading *.
// takes subdomains only, a plain name takes it and its subdomains); no
// domains allow every address.
func DomainAllowed(email string, domains []string) bool {
	_, host, ok := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	if !ok || host == "" || strings.ContainsAny(host, " @") {
		return false
	}
	if len(domains) == 0 {
		return true
	}
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSuffix(d, "."))
		if rest, sub := strings.CutPrefix(d, "*."); sub {
			if strings.HasSuffix(host, "."+rest) {
				return true
			}
		} else if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}
