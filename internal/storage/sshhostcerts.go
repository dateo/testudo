package storage

import (
	"context"
	"strings"
	"time"
)

// SSHHostCert is one host certificate the host CA issued (issue #13). It
// holds no secret: the certificate is public, and only its facts are kept.
type SSHHostCert struct {
	Serial       string    `json:"serial"`
	ResourceID   string    `json:"resource_id"`
	ResourceName string    `json:"resource_name"`
	Principals   []string  `json:"principals"`
	HostKeyFP    string    `json:"host_key_fp"`
	IssuedAt     time.Time `json:"issued_at"`
	ValidUntil   time.Time `json:"valid_until"`
	IssuedBy     string    `json:"issued_by"`
}

// RecordSSHHostCert keeps an issued host certificate.
func (s *Store) RecordSSHHostCert(ctx context.Context, c SSHHostCert) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO ssh_host_certs
		(serial, resource_id, resource_name, principals, host_key_fp, issued_at, valid_until, issued_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Serial, c.ResourceID, c.ResourceName, strings.Join(c.Principals, ","), c.HostKeyFP,
		c.IssuedAt.UnixMilli(), c.ValidUntil.UnixMilli(), c.IssuedBy)
	return err
}

// NewestSSHHostCerts is the newest host certificate of each resource, by
// resource id: the one that ends last.
func (s *Store) NewestSSHHostCerts(ctx context.Context) (map[string]SSHHostCert, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT serial, resource_id, resource_name, principals, host_key_fp, issued_at, valid_until, issued_by
		FROM ssh_host_certs ORDER BY valid_until`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]SSHHostCert{}
	for rows.Next() {
		var c SSHHostCert
		var principals string
		var issued, until int64
		if err := rows.Scan(&c.Serial, &c.ResourceID, &c.ResourceName, &principals, &c.HostKeyFP, &issued, &until, &c.IssuedBy); err != nil {
			return nil, err
		}
		if principals != "" {
			c.Principals = strings.Split(principals, ",")
		}
		c.IssuedAt, c.ValidUntil = time.UnixMilli(issued).UTC(), time.UnixMilli(until).UTC()
		out[c.ResourceID] = c // later rows end later
	}
	return out, rows.Err()
}
