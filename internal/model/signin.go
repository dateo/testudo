package model

import "slices"

// KindSignInSettings is the kind of the sign-in settings.
const KindSignInSettings Kind = "sign_in_settings"

func init() {
	register("sign-in-settings", "Sign-in settings", "system/settings", globalOny, func() Entity { return &SignInSettings{} })
}

// MFASourceValues are the identity sources Testudo can ask for its own
// one-time code, as a user's source names them.
var MFASourceValues = []string{"local", "host", "ldap", "radius", "tacacs", "oidc", "saml"}

// SignInSettings are how the console's sign-in works everywhere: whether
// everyone needs a second factor, and for which identity sources Testudo
// asks for its own one-time code. There is at most one, global. A role can
// require a second factor of its members as well (Role.RequireMFA).
type SignInSettings struct {
	_    KindDesc `kind:"name=sign_in_settings,label=Sign-in settings,group=iam,perm=iam.sign_in_settings,ai=read+propose,risk=high" doc:"SignInSettings are how the console's sign-in works everywhere: whether everyone needs a second factor, and for which identity sources Testudo asks for its own one-time code. There is at most one, global. A role can require a second factor of its members as well."`
	Meta `yaml:",inline"`
	// RequireMFA: every user of the sources in MFASources needs a second
	// factor, whatever their roles.
	RequireMFA bool `json:"require_mfa,omitempty" yaml:"require_mfa,omitempty" validate:"-" ui:"label=Everyone needs a second factor,order=10,help=Every user of the sources below signs in with a one-time code; a role can require it of its members alone" doc:"Every user of the sources in MFA sources signs in with a one-time code from an authenticator app, whatever their roles; a role can require it of its members alone. Who has none yet gets a session that can only set one up. Sessions that are open keep going; it applies from the next sign-in." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// MFASources are the identity sources Testudo asks for its code;
	// empty is local users only.
	MFASources []string `json:"mfa_sources,omitempty" yaml:"mfa_sources,omitempty" validate:"max=7,dive,oneof=local host ldap radius tacacs oidc saml" ui:"label=Testudo asks for its code at,widget=multi-select,order=20,help=Empty is local users only. Leave out a source whose own sign-in asks for a second factor already (an identity provider with MFA)" doc:"The identity sources whose users Testudo asks for its own one-time code when the switch or one of their roles requires a second factor; empty is local users only. A source that is left out is trusted to ask for a second factor itself, such as an identity provider with MFA." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (SignInSettings) Kind() Kind { return KindSignInSettings }

// AsksAt reports whether Testudo asks users of a source (a user's source:
// local, host, ldap ...) for its own code; s may be nil (local only).
func (s *SignInSettings) AsksAt(source string) bool {
	if s == nil || len(s.MFASources) == 0 {
		return source == "local"
	}
	return slices.Contains(s.MFASources, source)
}
