package model

import (
	"net/url"
	"regexp"
	"strings"
)

// MDM connections (docs/decisions/0044-mdm-posture.md): Testudo asks an
// MDM about the paired phones whose app reports the serial number the
// MDM pushed to it, and a device step that requires an MDM takes the
// MDM's view of the phone instead of the phone's own.

// MDMConnection is one MDM that Testudo reads device records from.
type MDMConnection struct {
	_               KindDesc `kind:"name=mdm_connection,label=MDM connection,group=access,perm=access.mdm_connection,ai=read,risk=high" doc:"MDMConnection is an MDM (Microsoft Intune or Jamf Pro) that Testudo reads the records of paired phones from, matched by the serial number the MDM pushes to the Testudo app, for device steps that require an MDM (ADR 0044)."`
	Meta            `yaml:",inline"`
	Type            string          `json:"type" yaml:"type" validate:"required,oneof=intune jamf" ui:"label=MDM,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"intune (Microsoft Intune, through Microsoft Graph) or jamf (Jamf Pro)."`
	Enabled         bool            `json:"enabled,omitempty" yaml:"enabled,omitempty" validate:"-" ui:"label=Enabled,order=15" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Testudo asks the MDM only while the connection is enabled."`
	TenantID        string          `json:"tenant_id,omitempty" yaml:"tenant_id,omitempty" validate:"max=64" ui:"label=Tenant ID,order=20,help=intune: the directory (tenant) ID of the app registration" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"intune: the Microsoft Entra directory (tenant) ID the app registration belongs to."`
	URL             string          `json:"url,omitempty" yaml:"url,omitempty" validate:"max=256" ui:"label=Server URL,order=20,help=jamf: such as https://example.jamfcloud.com" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url" doc:"jamf: the Jamf Pro server, such as https://example.jamfcloud.com."`
	ClientID        string          `json:"client_id" yaml:"client_id" validate:"required,max=256" ui:"label=Client ID,order=30,help=intune: the app registration's application ID; jamf: the API client's ID" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"intune: the application (client) ID of the app registration, which needs the application permission DeviceManagementManagedDevices.Read.All; jamf: the ID of an API client with the privilege Read Mobile Devices."`
	Credential      Ref[Credential] `json:"credential" yaml:"credential" validate:"required" ui:"label=Client secret,widget=ref-picker,ref=credential,role=authenticates_with,order=40,help=A password credential with the client secret" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential holding the client secret (a password credential). The secret stays in the secret store."`
	ComplianceGroup string          `json:"compliance_group,omitempty" yaml:"compliance_group,omitempty" validate:"max=128" ui:"label=Compliant devices group,order=50,help=jamf: the smart group whose members count as compliant; empty: no device counts as compliant" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"jamf: the name of the mobile device smart group whose members count as compliant, since Jamf Pro has no compliance verdict of its own for phones; empty: no device counts as compliant."`
}

func (MDMConnection) Kind() Kind { return KindMDMConnection }

// Rules of a connection: each MDM needs where to find it.
func (c *MDMConnection) Rules() []FieldError {
	var out []FieldError
	switch c.Type {
	case "intune":
		if !tenantID.MatchString(c.TenantID) {
			out = append(out, FieldError{Field: "tenant_id", Rule: "required", Message: "the directory (tenant) ID, a GUID or a domain such as example.onmicrosoft.com"})
		}
		if c.URL != "" || c.ComplianceGroup != "" {
			out = append(out, FieldError{Field: "url", Rule: "unused", Message: "Intune needs no server URL and has a compliance verdict of its own"})
		}
	case "jamf":
		if u, err := url.Parse(c.URL); err != nil || u.Scheme != "https" || u.Host == "" || (u.Path != "" && u.Path != "/") {
			out = append(out, FieldError{Field: "url", Rule: "https", Message: "the Jamf Pro server as https://host, such as https://example.jamfcloud.com"})
		}
		if c.TenantID != "" {
			out = append(out, FieldError{Field: "tenant_id", Rule: "unused", Message: "Jamf Pro has no tenant ID"})
		}
	}
	return out
}

var tenantID = regexp.MustCompile(`^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+)$`)

// serialPattern is what a serial number may look like: letters and
// digits. It goes into queries to the MDM, so nothing else passes.
var serialPattern = regexp.MustCompile(`^[A-Za-z0-9]{4,32}$`)

// ValidSerial says whether s can be a device's serial number.
func ValidSerial(s string) bool { return serialPattern.MatchString(s) }

// SameMDMUser says whether an MDM record's user (its user name or email)
// is the Testudo user, by username or email, ignoring case.
func SameMDMUser(u *User, mdmUser, mdmEmail string) bool {
	mine := []string{u.Username, u.Email}
	for _, theirs := range []string{mdmUser, mdmEmail} {
		for _, m := range mine {
			if theirs != "" && m != "" && strings.EqualFold(strings.TrimSpace(theirs), strings.TrimSpace(m)) {
				return true
			}
		}
	}
	return false
}
