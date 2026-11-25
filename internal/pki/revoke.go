package pki

import (
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/secrets"
)

// Revocation for the authorities that issue client certificates (network
// access, docs/design/nac/adr-nac.md R11): the revoked serials are kept in
// the secret store beside the CA's key (replicated with it), and the CA
// signs a CRL of them.

// Revoked is one revoked certificate.
type Revoked struct {
	Serial string    `json:"serial"` // hexadecimal, lower case
	At     time.Time `json:"at"`
	Reason string    `json:"reason,omitempty"`
}

func (c CA) revokedEntry() string {
	if c.Name == "" {
		return "internal-ca-revoked"
	}
	return c.Name + "-ca-revoked"
}

// RevokedList are the revoked serials, oldest first.
func (c CA) RevokedList() ([]Revoked, error) {
	raw, err := c.Secrets.Get(c.revokedEntry())
	if errors.Is(err, secrets.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Revoked
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("pki: the revocation list is unreadable: %w", err)
	}
	return out, nil
}

// IsRevoked says whether a serial (hexadecimal, any case, colons allowed)
// is revoked.
func (c CA) IsRevoked(serialHex string) (bool, error) {
	want := NormalizeSerial(serialHex)
	list, err := c.RevokedList()
	if err != nil {
		return false, err
	}
	for _, r := range list {
		if r.Serial == want {
			return true, nil
		}
	}
	return false, nil
}

// NormalizeSerial writes a serial as lower-case hexadecimal without
// separators or leading zeros.
func NormalizeSerial(s string) string {
	s = strings.ToLower(strings.NewReplacer(":", "", " ", "", "0x", "").Replace(s))
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}

// Revoke adds a serial to the revocation list; revoking twice is not an
// error.
func (c CA) Revoke(serialHex, reason string) error {
	if _, ok := new(big.Int).SetString(NormalizeSerial(serialHex), 16); !ok {
		return fmt.Errorf("pki: %q is not a hexadecimal serial", serialHex)
	}
	list, err := c.RevokedList()
	if err != nil {
		return err
	}
	want := NormalizeSerial(serialHex)
	for _, r := range list {
		if r.Serial == want {
			return nil
		}
	}
	list = append(list, Revoked{Serial: want, At: c.now().UTC(), Reason: reason})
	raw, _ := json.Marshal(list)
	return c.Secrets.Put(c.revokedEntry(), raw)
}

// CRL is the CA's certificate revocation list in PEM, good for valid; its
// number grows with the list and the time.
func (c CA) CRL(valid time.Duration) ([]byte, error) {
	cert, key, _, err := c.load()
	if err != nil {
		return nil, err
	}
	list, err := c.RevokedList()
	if err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].At.Before(list[j].At) })
	var entries []x509.RevocationListEntry
	for _, r := range list {
		sn, ok := new(big.Int).SetString(r.Serial, 16)
		if !ok {
			continue
		}
		entries = append(entries, x509.RevocationListEntry{SerialNumber: sn, RevocationTime: r.At})
	}
	now := c.now()
	der, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number: big.NewInt(now.Unix()), ThisUpdate: now.Add(-time.Minute), NextUpdate: now.Add(valid),
		RevokedCertificateEntries: entries,
	}, cert, key)
	if err != nil {
		return nil, err
	}
	return pemBlock("X509 CRL", der), nil
}
