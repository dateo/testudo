package model

import "time"

// Credentials (ADR 0007): a secret an integration uses, kept once and
// referenced. The object says what kind of secret it is and whether, when
// and by whom its value was set; the value itself is in the node's secret
// store as cred-<id>, written by PUT /credentials/{id}/value and never read
// back by any interface.

const KindCredential Kind = "credential"

func init() {
	register("credentials", "Credential", "objects/credentials", allLevels, func() Entity { return &Credential{} })
}

// Credential is a reusable, write-only secret.
type Credential struct {
	_    KindDesc `kind:"name=credential,label=Credential,group=objects,perm=objects.credential,actions=credential.use+credential.test,ai=none,risk=high" doc:"Credential is a reusable, write-only secret."`
	Meta `yaml:",inline"`
	// Type says how the value is presented: bearer (Authorization: Bearer),
	// header (in Header), query (as the parameter Param), basic (Username
	// and the value as password), oauth2_client (client ID and the value as
	// client secret at TokenURL), mtls (Certificate; no value), password
	// and psk (the value as it is).
	Type        string           `json:"type" yaml:"type" validate:"required,oneof=bearer header query basic oauth2_client mtls password psk" ui:"label=Type,widget=select,order=10" doc:"Type says how the value is presented: bearer (Authorization: Bearer), header (in Header), query (as the parameter Param), basic (Username and the value as password), oauth2_client (client ID and the value as client secret at TokenURL), mtls (Certificate; no value), password and psk (the value as it…" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Header      string           `json:"header,omitempty" yaml:"header,omitempty" validate:"required_if=Type header,omitempty,max=64" ui:"label=Header,order=20,help=The header the value goes in such as X-API-Key" doc:"The header the value goes in such as X-API-Key." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Param       string           `json:"param,omitempty" yaml:"param,omitempty" validate:"required_if=Type query,omitempty,max=64" ui:"label=Query parameter,order=21,help=The parameter the value goes in such as key" doc:"The parameter the value goes in such as key." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Username    string           `json:"username,omitempty" yaml:"username,omitempty" validate:"required_if=Type basic,omitempty,max=128" ui:"label=User name,order=22" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The account name sent with the password (basic credentials)."`
	TokenURL    string           `json:"token_url,omitempty" yaml:"token_url,omitempty" validate:"required_if=Type oauth2_client,omitempty,url" ui:"label=Token URL,order=23" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url" doc:"The OAuth2 token endpoint the client credentials are exchanged at."`
	ClientID    string           `json:"client_id,omitempty" yaml:"client_id,omitempty" validate:"required_if=Type oauth2_client,omitempty,max=256" ui:"label=Client ID,order=24" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The OAuth2 client ID; the client secret is the credential's value."`
	Scopes      []string         `json:"scopes,omitempty" yaml:"scopes,omitempty" validate:"max=16,dive,max=128" ui:"label=Scopes,widget=list,list=text,order=25" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The OAuth2 scopes asked for with the token; empty asks for none."`
	Certificate Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Client certificate,widget=ref-picker,ref=certificate,role=signs_with,order=26" ref:"role=signs_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The client certificate presented with the credential (mutual TLS)."`
	Expires     string           `json:"expires,omitempty" yaml:"expires,omitempty" validate:"omitempty,datetime=2006-01-02" ui:"label=Expires,order=30,help=The last day it works; Testudo warns two weeks ahead" doc:"The last day it works; Testudo warns two weeks ahead." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ValueSet    bool             `json:"value_set,omitempty" yaml:"value_set,omitempty" validate:"-" ui:"label=Value set,widget=readonly,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"Whether the node's secret store holds a value for the credential; the value itself is never shown."`
	SetAt       time.Time        `json:"set_at,omitzero" yaml:"set_at,omitempty" validate:"-" ui:"label=Value set at,widget=readonly,order=41" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the value was last set; set by the server."`
	SetBy       string           `json:"set_by,omitempty" yaml:"set_by,omitempty" validate:"max=128" ui:"label=Value set by,widget=readonly,order=42" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"Who last set the value; set by the server."`
}

func (Credential) Kind() Kind { return KindCredential }

// NeedsValue reports whether a credential of this type has a secret value.
func (c *Credential) NeedsValue() bool { return c.Type != "mtls" }
