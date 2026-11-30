// Package sshca is a minimal SSH user certificate authority for brokered
// shell access: instead of handing a user a standing key for a target, Testudo
// signs the user's own public key with a certificate that is valid exactly for
// the grant window, for exactly the login the resource allows, and only from
// the user's tunnel addresses. Targets trust the CA (`TrustedUserCAKeys`), so
// no per-host authorized_keys churn and nothing to revoke afterwards - the
// certificate simply expires with the grant.
//
// Secrets rule: the CA private key is generated in-process, written 0600, and
// never logged, exported or placed on the event bus. Only the public key leaves
// this package.
package sshca

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/noahzmr/testudo/internal/secrets"
)

// Entries of the secret store (issue #21): the cluster replicates them,
// so every member signs with the same keys. Each is an OpenSSH private key.
const (
	UserKeyEntry = "ssh-user-ca"
	// The host CA (docs/decisions/0036-access-by-name.md, DA6) is a key of
	// its own: what clients trust for hosts cannot sign logins, and the
	// other way round.
	HostKeyEntry = "ssh-host-ca"
)

// The files of the CA from before it was shared: a member's own keys in
// <storage>/sshca. The member that makes the shared CA takes its own
// over, so the targets and clients that trust it keep working.
const (
	legacyUserFile = "ca"
	legacyHostFile = "host_ca"
)

// HostValidity is how long a host certificate is valid.
const HostValidity = 365 * 24 * time.Hour

// ErrNotYet is a CA another member makes and that has not arrived yet.
var ErrNotYet = errors.New("sshca: the SSH CA is made by the cluster's leader and has not arrived yet")

// Secrets is the part of the secret store the CA uses.
type Secrets interface {
	Get(name string) ([]byte, error)
	Put(name string, value []byte) error
}

// Options say where the CA's keys are.
type Options struct {
	// Secrets is the (replicated) secret store holding the keys.
	Secrets Secrets
	// MayCreate says whether this process may make the keys when the
	// store has none; nil means it may. A cluster lets only its leader.
	MayCreate func() bool
	// LegacyDir holds the keys of this member from before the CA was
	// shared; empty is none.
	LegacyDir string
}

// CA signs user certificates with one Ed25519 key, and host certificates
// with another; both are the cluster's.
type CA struct {
	mu        sync.Mutex
	legacyDir string
	signer    ssh.Signer
	host      ssh.Signer
	now       func() time.Time
}

// Open loads the cluster's CA keys, making them on first use where that
// is allowed: from this member's own keys of before when it has them,
// fresh otherwise. ErrNotYet when another member makes them.
func Open(o Options) (*CA, error) {
	if o.Secrets == nil {
		return nil, errors.New("sshca: a secret store is required")
	}
	ca := &CA{legacyDir: o.LegacyDir, now: time.Now}
	var err error
	if ca.signer, err = load(o, UserKeyEntry, legacyUserFile, "testudo ssh ca"); err != nil {
		return nil, err
	}
	if ca.host, err = load(o, HostKeyEntry, legacyHostFile, "testudo ssh host ca"); err != nil {
		return nil, err
	}
	return ca, nil
}

// OpenDir is Open on a store of its own in dir, with no cluster: for a
// single node and tests.
func OpenDir(dir string) (*CA, error) {
	if dir == "" {
		return nil, errors.New("sshca: directory required")
	}
	return Open(Options{Secrets: secrets.Store{Dir: dir}})
}

// load reads a key from the store, or makes it.
func load(o Options, entry, legacy, comment string) (ssh.Signer, error) {
	raw, err := o.Secrets.Get(entry)
	if err == nil {
		signer, perr := ssh.ParsePrivateKey(raw)
		if perr != nil {
			return nil, fmt.Errorf("sshca: parse %s: %w", entry, perr)
		}
		return signer, nil
	}
	if !errors.Is(err, secrets.ErrNotFound) {
		return nil, fmt.Errorf("sshca: read %s: %w", entry, err)
	}
	if o.MayCreate != nil && !o.MayCreate() {
		return nil, ErrNotYet
	}
	// This member's key of before becomes the cluster's.
	if o.LegacyDir != "" {
		if old, err := os.ReadFile(filepath.Join(o.LegacyDir, legacy)); err == nil {
			if signer, perr := ssh.ParsePrivateKey(old); perr == nil {
				if err := o.Secrets.Put(entry, old); err != nil {
					return nil, err
				}
				return signer, nil
			}
		}
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return nil, err
	}
	if err := o.Secrets.Put(entry, pem.EncodeToMemory(block)); err != nil {
		return nil, err
	}
	return ssh.NewSignerFromKey(priv)
}

// Previous are this member's keys of before that are not the cluster's:
// targets and clients that were set up with them still trust them until
// they are removed there. Nothing is signed with them any more.
func (c *CA) Previous() (user, host string) {
	old := func(file string, now ssh.Signer) string {
		if c.legacyDir == "" {
			return ""
		}
		raw, err := os.ReadFile(filepath.Join(c.legacyDir, file))
		if err != nil {
			return ""
		}
		signer, err := ssh.ParsePrivateKey(raw)
		if err != nil || string(signer.PublicKey().Marshal()) == string(now.PublicKey().Marshal()) {
			return ""
		}
		return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	}
	return old(legacyUserFile, c.signer), old(legacyHostFile, c.host)
}

// HostPublicKey is the host CA's public key in authorized_keys format.
func (c *CA) HostPublicKey() string {
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(c.host.PublicKey())))
}

// HostFingerprint is the SHA-256 fingerprint of the host CA key.
func (c *CA) HostFingerprint() string { return ssh.FingerprintSHA256(c.host.PublicKey()) }

// KnownHostsLine is the known_hosts line that makes a client trust the host
// CA for the patterns (names and addresses, comma separated in the line).
func (c *CA) KnownHostsLine(patterns []string) string {
	if len(patterns) == 0 {
		return ""
	}
	return "@cert-authority " + strings.Join(patterns, ",") + " " + c.HostPublicKey()
}

// HostRequest describes one host certificate.
type HostRequest struct {
	HostPublicKey string   // the target's host key, authorized_keys format
	KeyID         string   // recorded in the certificate
	Principals    []string // the names and addresses the host is reached by
}

// SignHost issues a host certificate valid from now for HostValidity.
func (c *CA) SignHost(req HostRequest) (string, time.Time, error) {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(req.HostPublicKey)))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sshca: host public key: %w", err)
	}
	if _, isCert := pub.(*ssh.Certificate); isCert {
		return "", time.Time{}, errors.New("sshca: a certificate cannot be signed again; supply the plain host key")
	}
	if len(req.Principals) == 0 {
		return "", time.Time{}, errors.New("sshca: a host certificate needs at least one name")
	}
	for _, p := range req.Principals {
		if strings.TrimSpace(p) == "" || strings.ContainsAny(p, " \t\n,") {
			return "", time.Time{}, fmt.Errorf("sshca: invalid principal %q", p)
		}
	}
	now := c.now()
	until := now.Add(HostValidity)
	var serial [8]byte
	if _, err := rand.Read(serial[:]); err != nil {
		return "", time.Time{}, err
	}
	cert := &ssh.Certificate{
		Key: pub, CertType: ssh.HostCert, KeyId: req.KeyID,
		Serial:          binaryUint64(serial),
		ValidPrincipals: append([]string(nil), req.Principals...),
		// A little in the past: clocks of targets lag.
		ValidAfter:  uint64(now.Add(-5 * time.Minute).Unix()),
		ValidBefore: uint64(until.Unix()),
	}
	c.mu.Lock()
	err = cert.SignCert(rand.Reader, c.host)
	c.mu.Unlock()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sshca: sign host: %w", err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(cert))), until, nil
}

func binaryUint64(b [8]byte) uint64 {
	var v uint64
	for _, x := range b {
		v = v<<8 | uint64(x)
	}
	return v
}

// generate creates and persists a new Ed25519 CA key pair.
// PublicKey returns the CA public key in authorized_keys format - the line to
// put in the targets' TrustedUserCAKeys file.
func (c *CA) PublicKey() string {
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(c.signer.PublicKey())))
}

// Fingerprint returns the SHA-256 fingerprint of the CA key.
func (c *CA) Fingerprint() string { return ssh.FingerprintSHA256(c.signer.PublicKey()) }

// Request describes one certificate to issue.
type Request struct {
	UserPublicKey string    // the user's own public key, authorized_keys format
	KeyID         string    // free text recorded in the cert; use the grant id + user
	Principals    []string  // logins the cert is valid for (the resource's login)
	ValidAfter    time.Time // grant start
	ValidBefore   time.Time // grant end
	SourceAddrs   []string  // peer tunnel addresses (CIDRs) the cert may be used from
	// Extensions are added to the certificate's own (name@domain keys);
	// sshd ignores those it does not know.
	Extensions map[string]string
}

// Sign issues a user certificate. The certificate is returned in
// authorized_keys format (OpenSSH *-cert.pub); it contains no secret.
func (c *CA) Sign(req Request) (string, error) {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(req.UserPublicKey)))
	if err != nil {
		return "", fmt.Errorf("sshca: user public key: %w", err)
	}
	if _, isCert := pub.(*ssh.Certificate); isCert {
		return "", errors.New("sshca: a certificate cannot be signed again; supply the plain public key")
	}
	if len(req.Principals) == 0 {
		return "", errors.New("sshca: at least one principal required")
	}
	for _, p := range req.Principals {
		if strings.TrimSpace(p) == "" || strings.ContainsAny(p, " \t\n,") {
			return "", fmt.Errorf("sshca: invalid principal %q", p)
		}
	}
	if req.ValidBefore.IsZero() || !req.ValidBefore.After(req.ValidAfter) {
		return "", errors.New("sshca: validity window must end after it starts")
	}
	now := c.now()
	if !req.ValidBefore.After(now) {
		return "", errors.New("sshca: validity window already ended")
	}
	var serial [8]byte
	if _, err := rand.Read(serial[:]); err != nil {
		return "", err
	}
	cert := &ssh.Certificate{
		Key:             pub,
		Serial:          uint64(serial[0])<<56 | uint64(serial[1])<<48 | uint64(serial[2])<<40 | uint64(serial[3])<<32 | uint64(serial[4])<<24 | uint64(serial[5])<<16 | uint64(serial[6])<<8 | uint64(serial[7]),
		CertType:        ssh.UserCert,
		KeyId:           req.KeyID,
		ValidPrincipals: append([]string(nil), req.Principals...),
		ValidAfter:      uint64(req.ValidAfter.Unix()),
		ValidBefore:     uint64(req.ValidBefore.Unix()),
		Permissions: ssh.Permissions{
			CriticalOptions: map[string]string{},
			Extensions: map[string]string{
				"permit-pty":              "",
				"permit-user-rc":          "",
				"permit-agent-forwarding": "",
			},
		},
	}
	for k, v := range req.Extensions {
		if !strings.Contains(k, "@") {
			return "", fmt.Errorf("sshca: extension %q is not name@domain", k)
		}
		cert.Permissions.Extensions[k] = v
	}
	if len(req.SourceAddrs) > 0 {
		cert.Permissions.CriticalOptions["source-address"] = strings.Join(req.SourceAddrs, ",")
	}
	c.mu.Lock()
	err = cert.SignCert(rand.Reader, c.signer)
	c.mu.Unlock()
	if err != nil {
		return "", fmt.Errorf("sshca: sign: %w", err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(cert))), nil
}

// Parse decodes a certificate produced by Sign (for tests and display).
func Parse(certLine string) (*ssh.Certificate, error) {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(certLine)))
	if err != nil {
		return nil, err
	}
	cert, ok := pub.(*ssh.Certificate)
	if !ok {
		return nil, errors.New("not a certificate")
	}
	return cert, nil
}

// KeyFingerprint is the SHA-256 fingerprint of a public key line, or "".
func KeyFingerprint(line string) string {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(line)))
	if err != nil {
		return ""
	}
	return ssh.FingerprintSHA256(pub)
}
