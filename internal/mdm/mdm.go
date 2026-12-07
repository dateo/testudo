// Package mdm reads device records from an MDM (docs/decisions/0044-mdm-posture.md):
// Microsoft Intune through Microsoft Graph, and Jamf Pro. A client logs
// in with OAuth2 client credentials, keeps its token until shortly before
// it expires, and looks up one device by its serial number. It never
// lists or copies the MDM's inventory.
package mdm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// Record is what an MDM says about one device.
type Record struct {
	// ID is the MDM's own id of the device.
	ID        string
	User      string // the MDM's user name of the device's user
	Email     string
	OS        string // ios, android, macos, windows or linux; "" when unknown
	OSVersion string
	Managed   bool
	Encrypted bool
	// Passcode is whether a passcode is set; nil when the MDM does not
	// say (Intune).
	Passcode   *bool
	Compliant  bool
	Jailbroken bool
	// LastContact is when the device last reported to the MDM.
	LastContact time.Time
}

// Posture is the record as a device posture for the paired device.
func (r *Record) Posture(device string) model.DevicePosture {
	return model.DevicePosture{Device: device, OS: r.OS, OSVersion: r.OSVersion, ScreenLock: r.Passcode != nil && *r.Passcode,
		DiskEncrypted: r.Encrypted, Managed: r.Managed, FromMDM: true, Compliant: r.Compliant, Jailbroken: r.Jailbroken, ReportedAt: r.LastContact}
}

// Client looks up devices in one MDM.
type Client interface {
	// Lookup is the record of the device with the serial number; nil
	// and no error when the MDM has none.
	Lookup(ctx context.Context, serial string) (*Record, error)
}

// New is the client for a connection, with its client secret.
func New(c *model.MDMConnection, secret string, hc *http.Client) (Client, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	switch c.Type {
	case "intune":
		return &Intune{Tenant: c.TenantID, ClientID: c.ClientID, Secret: secret, HTTP: hc}, nil
	case "jamf":
		return &Jamf{URL: strings.TrimSuffix(c.URL, "/"), ClientID: c.ClientID, Secret: secret, ComplianceGroup: c.ComplianceGroup, HTTP: hc}, nil
	}
	return nil, fmt.Errorf("unknown MDM %q", c.Type)
}

// ErrSerial is a serial number that cannot be one.
var ErrSerial = errors.New("not a serial number")

// token is an OAuth2 access token and when to stop using it.
type token struct {
	mu    sync.Mutex
	value string
	until time.Time
}

// get returns the token, fetching a new one at tokenURL when it is
// missing or about to expire.
func (t *token) get(ctx context.Context, hc *http.Client, tokenURL string, form url.Values) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.value != "" && time.Now().Before(t.until) {
		return t.value, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := do(hc, req, &out); err != nil {
		return "", fmt.Errorf("token: %w", err)
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("token: no access token (%s %s)", out.Error, firstLine(out.Description))
	}
	life := time.Duration(out.ExpiresIn) * time.Second
	if life <= 0 {
		life = 5 * time.Minute
	}
	t.value, t.until = out.AccessToken, time.Now().Add(life*9/10)
	return t.value, nil
}

// forget drops the token, after the MDM refused it.
func (t *token) forget() { t.mu.Lock(); t.value = ""; t.mu.Unlock() }

// errStatus is a reply that is not 2xx.
type errStatus struct {
	code int
	body string
}

func (e *errStatus) Error() string { return fmt.Sprintf("HTTP %d: %s", e.code, e.body) }

// do sends a request and decodes a JSON reply into out.
func do(hc *http.Client, req *http.Request, out any) error {
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode/100 != 2 {
		// A token endpoint answers errors as JSON too: keep them readable.
		var e struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		if json.Unmarshal(b, &e) == nil && e.Error != "" {
			return &errStatus{resp.StatusCode, e.Error + " " + firstLine(e.Description)}
		}
		return &errStatus{resp.StatusCode, firstLine(string(b))}
	}
	return json.Unmarshal(b, out)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

// unauthorized says whether the MDM refused the token.
func unauthorized(err error) bool {
	var e *errStatus
	return errors.As(err, &e) && e.code == http.StatusUnauthorized
}

// osName is an MDM's name of a system as a posture's.
func osName(s string) string {
	switch l := strings.ToLower(strings.TrimSpace(s)); {
	case l == "ios" || l == "ipados" || strings.HasPrefix(l, "iphone") || strings.HasPrefix(l, "ipad"):
		return "ios"
	case l == "android" || strings.HasPrefix(l, "android"):
		return "android"
	case l == "macos" || l == "mac os" || l == "macmdm" || l == "osx":
		return "macos"
	case l == "windows":
		return "windows"
	case l == "linux":
		return "linux"
	}
	return ""
}

// jailbroken reads an MDM's jailbreak status: only a status that says
// so counts ("Jailbroken", "jailbroken"); "not jailbroken" and unknown
// do not.
func jailbroken(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "jailbr") && !strings.Contains(l, "not")
}
