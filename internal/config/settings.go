package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// SettingsStore is a thread-safe, JSON-backed live store for tunable
// thresholds. The Settings TUI mutates it; analyzers read snapshots.
type SettingsStore struct {
	mu   sync.RWMutex
	path string
	cur  Thresholds
	// legacy is the old Guacamole integration of the file, until it is
	// a remote gateway.
	legacy LegacyGuacamole
	// noSecrets: the model keeps the integrations' secrets as credentials
	// now; the file no longer does.
	noSecrets bool
}

// DropSecrets stops the file from keeping the integrations' secrets (the
// Sentry DSN, the MaxMind licence key) once the
// model holds them as credentials, and rewrites it without them.
func (s *SettingsStore) DropSecrets() error {
	s.mu.Lock()
	if s.noSecrets {
		s.mu.Unlock()
		return nil
	}
	s.noSecrets = true
	s.mu.Unlock()
	return s.Save()
}

func NewSettingsStore(path string) *SettingsStore {
	return &SettingsStore{path: path, cur: DefaultThresholds()}
}

// Load reads the JSON file if present. Missing file is not an error - the
// store keeps DefaultThresholds.
func (s *SettingsStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read settings: %w", err)
	}
	var stored persistedThresholds
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("parse settings: %w", err)
	}
	s.cur = stored.toThresholds()
	s.legacy = stored.LegacyGuacamole
	return nil
}

// Save writes the current thresholds to disk atomically (write tmp + rename).
func (s *SettingsStore) Save() error {
	s.mu.RLock()
	snap := s.cur
	path := s.path
	drop := s.noSecrets
	legacy := s.legacy
	s.mu.RUnlock()

	p := persistedFromThresholds(snap)
	p.LegacyGuacamole = legacy
	if drop {
		p.SentryDSN, p.MaxMindLicenseKey = "", ""
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil { // 0600: may hold integration credentials
		return err
	}
	return os.Rename(tmp, path)
}

// Snapshot returns a copy callers can read without holding the lock.
func (s *SettingsStore) Snapshot() Thresholds {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cur
}

// Update applies fn under the write lock and persists the result.
func (s *SettingsStore) Update(fn func(*Thresholds)) error {
	s.mu.Lock()
	fn(&s.cur)
	snap := s.cur
	s.mu.Unlock()
	_ = snap // captured by Save() via RLock
	return s.Save()
}

// persistedThresholds is the on-disk form - durations stored as seconds.
type persistedThresholds struct {
	PacketLossPct       float64 `json:"packet_loss_pct"`
	DNSLatencyMs        float64 `json:"dns_latency_ms"`
	JitterMs            float64 `json:"jitter_ms"`
	RTTMs               float64 `json:"rtt_ms"`
	RetransmissionsPct  float64 `json:"retransmissions_pct"`
	IncidentCooldownSec float64 `json:"incident_cooldown_sec"`
	AllowNetopsWrite    bool    `json:"allow_netops_write"`
	SentryDSN           string  `json:"sentry_dsn"`
	IPFIXEnabled        bool    `json:"ipfix_enabled"`
	IPFIXEndpoint       string  `json:"ipfix_endpoint"`
	IPFIXIntervalSec    int     `json:"ipfix_interval_sec"`
	IPFIXDomainID       uint32  `json:"ipfix_domain_id"`
	IPFIXProtocol       string  `json:"ipfix_protocol,omitempty"`
	EBPFEnabled         bool    `json:"ebpf_enabled"`
	FlowRetransPct      float64 `json:"flow_retrans_pct"`
	ExpectedDownMbps    float64 `json:"expected_down_mbps"`
	ExpectedUpMbps      float64 `json:"expected_up_mbps"`
	MaxMindEnabled      bool    `json:"maxmind_enabled"`
	MaxMindDBDir        string  `json:"maxmind_db_dir"`
	MaxMindAccountID    string  `json:"maxmind_account_id"`
	MaxMindLicenseKey   string  `json:"maxmind_license_key"`
	MaxMindEditions     string  `json:"maxmind_editions"`
	MaxMindAutoUpdate   bool    `json:"maxmind_auto_update"`
	MaxMindRefreshHours int     `json:"maxmind_refresh_hours"`
	LegacyGuacamole
}

// LegacyGuacamole is the Guacamole integration a settings.json from before
// the model kept: read once, to become a remote gateway, and carried in
// the file until then (docs/decisions/0046-managed-guacd.md).
type LegacyGuacamole struct {
	URL         string `json:"guacamole_url,omitempty"`
	APIUser     string `json:"guacamole_api_user,omitempty"`
	APIPassword string `json:"guacamole_api_password,omitempty"`
}

// LegacyGuacamole returns the file's old Guacamole integration.
func (s *SettingsStore) LegacyGuacamole() LegacyGuacamole {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.legacy
}

// DropLegacyGuacamole forgets the old Guacamole integration once it is a
// remote gateway, and rewrites the file without it.
func (s *SettingsStore) DropLegacyGuacamole() error {
	s.mu.Lock()
	if s.legacy == (LegacyGuacamole{}) {
		s.mu.Unlock()
		return nil
	}
	s.legacy = LegacyGuacamole{}
	s.mu.Unlock()
	return s.Save()
}

func (p persistedThresholds) toThresholds() Thresholds {
	return Thresholds{
		PacketLossPct:       p.PacketLossPct,
		DNSLatencyMs:        p.DNSLatencyMs,
		JitterMs:            p.JitterMs,
		RTTMs:               p.RTTMs,
		RetransmissionsPct:  p.RetransmissionsPct,
		IncidentCooldown:    time.Duration(p.IncidentCooldownSec * float64(time.Second)),
		AllowNetopsWrite:    p.AllowNetopsWrite,
		SentryDSN:           p.SentryDSN,
		IPFIXEnabled:        p.IPFIXEnabled,
		IPFIXEndpoint:       p.IPFIXEndpoint,
		IPFIXIntervalSec:    p.IPFIXIntervalSec,
		IPFIXDomainID:       p.IPFIXDomainID,
		IPFIXProtocol:       p.IPFIXProtocol,
		EBPFEnabled:         p.EBPFEnabled,
		FlowRetransPct:      p.FlowRetransPct,
		ExpectedDownMbps:    p.ExpectedDownMbps,
		ExpectedUpMbps:      p.ExpectedUpMbps,
		MaxMindEnabled:      p.MaxMindEnabled,
		MaxMindDBDir:        p.MaxMindDBDir,
		MaxMindAccountID:    p.MaxMindAccountID,
		MaxMindLicenseKey:   p.MaxMindLicenseKey,
		MaxMindEditions:     p.MaxMindEditions,
		MaxMindAutoUpdate:   p.MaxMindAutoUpdate,
		MaxMindRefreshHours: p.MaxMindRefreshHours,
	}
}

func persistedFromThresholds(t Thresholds) persistedThresholds {
	return persistedThresholds{
		PacketLossPct:       t.PacketLossPct,
		DNSLatencyMs:        t.DNSLatencyMs,
		JitterMs:            t.JitterMs,
		RTTMs:               t.RTTMs,
		RetransmissionsPct:  t.RetransmissionsPct,
		IncidentCooldownSec: t.IncidentCooldown.Seconds(),
		AllowNetopsWrite:    t.AllowNetopsWrite,
		SentryDSN:           t.SentryDSN,
		IPFIXEnabled:        t.IPFIXEnabled,
		IPFIXEndpoint:       t.IPFIXEndpoint,
		IPFIXIntervalSec:    t.IPFIXIntervalSec,
		IPFIXDomainID:       t.IPFIXDomainID,
		IPFIXProtocol:       t.IPFIXProtocol,
		EBPFEnabled:         t.EBPFEnabled,
		FlowRetransPct:      t.FlowRetransPct,
		ExpectedDownMbps:    t.ExpectedDownMbps,
		ExpectedUpMbps:      t.ExpectedUpMbps,
		MaxMindEnabled:      t.MaxMindEnabled,
		MaxMindDBDir:        t.MaxMindDBDir,
		MaxMindAccountID:    t.MaxMindAccountID,
		MaxMindLicenseKey:   t.MaxMindLicenseKey,
		MaxMindEditions:     t.MaxMindEditions,
		MaxMindAutoUpdate:   t.MaxMindAutoUpdate,
		MaxMindRefreshHours: t.MaxMindRefreshHours,
	}
}
