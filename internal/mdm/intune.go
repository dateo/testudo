package mdm

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// Intune reads managed devices from Microsoft Graph. The app
// registration needs the application permission
// DeviceManagementManagedDevices.Read.All.
type Intune struct {
	Tenant, ClientID, Secret string
	HTTP                     *http.Client
	// LoginURL and GraphURL are Microsoft's; tests point them elsewhere.
	LoginURL, GraphURL string

	tok token
}

const intuneSelect = "id,userPrincipalName,emailAddress,operatingSystem,osVersion,isEncrypted,complianceState,jailBroken,managementAgent,lastSyncDateTime"

// Lookup asks Graph for the managed devices with the serial number. A
// device enrolled again shows up more than once; the one that synced
// last counts.
func (c *Intune) Lookup(ctx context.Context, serial string) (*Record, error) {
	if !model.ValidSerial(serial) {
		return nil, ErrSerial
	}
	login, graph := c.LoginURL, c.GraphURL
	if login == "" {
		login = "https://login.microsoftonline.com"
	}
	if graph == "" {
		graph = "https://graph.microsoft.com"
	}
	q := url.Values{"$filter": {"serialNumber eq '" + serial + "'"}, "$select": {intuneSelect}}
	var out struct {
		Value []struct {
			ID               string    `json:"id"`
			UPN              string    `json:"userPrincipalName"`
			Email            string    `json:"emailAddress"`
			OS               string    `json:"operatingSystem"`
			OSVersion        string    `json:"osVersion"`
			Encrypted        bool      `json:"isEncrypted"`
			Compliance       string    `json:"complianceState"`
			JailBroken       string    `json:"jailBroken"`
			ManagementAgent  string    `json:"managementAgent"`
			LastSyncDateTime time.Time `json:"lastSyncDateTime"`
		} `json:"value"`
	}
	for try := 0; ; try++ {
		tok, err := c.tok.get(ctx, c.HTTP, login+"/"+url.PathEscape(c.Tenant)+"/oauth2/v2.0/token", url.Values{
			"grant_type": {"client_credentials"}, "client_id": {c.ClientID}, "client_secret": {c.Secret},
			"scope": {"https://graph.microsoft.com/.default"},
		})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, graph+"/v1.0/deviceManagement/managedDevices?"+q.Encode(), nil)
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
	for _, d := range out.Value {
		if best != nil && !d.LastSyncDateTime.After(best.LastContact) {
			continue
		}
		best = &Record{ID: d.ID, User: d.UPN, Email: d.Email, OS: osName(d.OS), OSVersion: d.OSVersion,
			// An Exchange ActiveSync partnership alone is not management.
			Managed:   d.ManagementAgent != "eas",
			Encrypted: d.Encrypted, Compliant: d.Compliance == "compliant", Jailbroken: jailbroken(d.JailBroken),
			LastContact: d.LastSyncDateTime}
	}
	return best, nil
}
