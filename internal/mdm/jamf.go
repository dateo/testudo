package mdm

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// Jamf reads mobile devices from Jamf Pro. The API client needs the
// privilege Read Mobile Devices. Jamf Pro has no compliance verdict of
// its own for phones: members of ComplianceGroup (a smart group) count as
// compliant, and with no group no device does.
type Jamf struct {
	URL, ClientID, Secret, ComplianceGroup string
	HTTP                                   *http.Client

	tok token
}

// jamfDevice is a device of GET /api/v2/mobile-devices/detail with the
// sections Lookup asks for. Jamf Pro has named a few security fields in
// two ways; both are read.
type jamfDevice struct {
	ID         string `json:"mobileDeviceId"`
	DeviceType string `json:"deviceType"`
	General    struct {
		OSVersion       string `json:"osVersion"`
		Managed         bool   `json:"managed"`
		LastInventory   string `json:"lastInventoryUpdateDate"`
		LastContactDate string `json:"lastContactDate"`
	} `json:"general"`
	UserAndLocation struct {
		Username string `json:"username"`
		Email    string `json:"emailAddress"`
	} `json:"userAndLocation"`
	Security struct {
		DataProtected   *bool  `json:"dataProtected"`
		DataProtection  *bool  `json:"dataProtection"`
		PasscodePresent *bool  `json:"passcodePresent"`
		JailbreakStatus string `json:"jailbreakStatus"`
		JailBreakFound  *bool  `json:"jailBreakDetected"`
	} `json:"security"`
	Groups []struct {
		Name string `json:"groupName"`
	} `json:"groups"`
}

// Lookup asks Jamf Pro for the mobile device with the serial number.
func (c *Jamf) Lookup(ctx context.Context, serial string) (*Record, error) {
	if !model.ValidSerial(serial) {
		return nil, ErrSerial
	}
	q := url.Values{
		"section": {"GENERAL", "USER_AND_LOCATION", "SECURITY", "GROUPS"},
		"filter":  {`serialNumber=="` + serial + `"`},
		// One device's broken section must not hide the others.
		"exception-handling": {"LENIENT"},
	}
	var out struct {
		Results []jamfDevice `json:"results"`
	}
	for try := 0; ; try++ {
		tok, err := c.tok.get(ctx, c.HTTP, c.URL+"/api/v1/oauth/token", url.Values{
			"grant_type": {"client_credentials"}, "client_id": {c.ClientID}, "client_secret": {c.Secret},
		})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/api/v2/mobile-devices/detail?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")
		err = do(c.HTTP, req, &out)
		if unauthorized(err) && try == 0 {
			c.tok.forget()
			continue
		}
		if err != nil {
			return nil, err
		}
		break
	}
	var best *Record
	for _, d := range out.Results {
		r := c.record(d)
		if best == nil || r.LastContact.After(best.LastContact) {
			best = r
		}
	}
	return best, nil
}

func (c *Jamf) record(d jamfDevice) *Record {
	first := func(bs ...*bool) bool {
		for _, b := range bs {
			if b != nil {
				return *b
			}
		}
		return false
	}
	r := &Record{ID: d.ID, User: d.UserAndLocation.Username, Email: d.UserAndLocation.Email, OSVersion: d.General.OSVersion,
		Managed: d.General.Managed, Encrypted: first(d.Security.DataProtected, d.Security.DataProtection), Passcode: d.Security.PasscodePresent,
		Jailbroken: jailbroken(d.Security.JailbreakStatus) || first(d.Security.JailBreakFound)}
	r.OS = osName(d.DeviceType)
	if r.OS == "" {
		r.OS = "ios" // Jamf Pro's mobile devices are iPhones and iPads
	}
	for _, g := range d.Groups {
		if c.ComplianceGroup != "" && strings.EqualFold(g.Name, c.ComplianceGroup) {
			r.Compliant = true
		}
	}
	// The inventory update is when the device last sent its state.
	for _, s := range []string{d.General.LastInventory, d.General.LastContactDate} {
		if t, ok := jamfTime(s); ok {
			r.LastContact = t
			break
		}
	}
	return r
}

// jamfTime reads Jamf Pro's timestamps (RFC 3339, with or without a
// fraction or zone).
func jamfTime(s string) (time.Time, bool) {
	for _, f := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04:05.000"} {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
