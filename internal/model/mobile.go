package model

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/base64"
)

// Paired phones (ADR 0042): the app on a phone, paired once from a
// signed-in console session by a QR code. Its key lives in the phone's
// Secure Enclave; the model keeps the public half, which signs the
// renewal of the device's short-lived tokens.

const KindMobileDevice Kind = "mobile_device"

func init() {
	register("mobile-devices", "Mobile device", "system/mobile-devices", globalOny, func() Entity { return &MobileDevice{} })
}

// MobileDevice is a phone paired with the console.
type MobileDevice struct {
	_         KindDesc `kind:"name=mobile_device,label=Mobile device,group=iam,perm=iam.mobile_device,ai=none,risk=high" doc:"MobileDevice is a phone paired with the console (ADR 0042): the Testudo app, whose key in the phone's Secure Enclave renews its short-lived tokens. Disabling or deleting it signs the phone out."`
	Meta      `yaml:",inline"`
	User      Ref[User] `json:"user" yaml:"user" validate:"required" ui:"label=User,widget=ref-picker,ref=user,role=belongs_to,order=10" ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The person the phone was paired for; it acts as them."`
	Platform  string    `json:"platform" yaml:"platform" validate:"required,oneof=ios android" ui:"label=Platform,widget=readonly,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The phone's system: ios or android."`
	PublicKey string    `json:"public_key" yaml:"public_key" validate:"required,max=512" ui:"label=Device key,widget=readonly,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The public half of the key in the phone's Secure Enclave (P-256, base64 of its SubjectPublicKeyInfo); it signs the renewal of the phone's tokens. The private half never leaves the phone."`
	Disabled  bool      `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=40,help=Signs the phone out until enabled again" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Signs the phone out until enabled again; deleting it signs it out for good."`
}

func (MobileDevice) Kind() Kind { return KindMobileDevice }

// Rules of a device: its key is an EC P-256 public key.
func (d *MobileDevice) Rules() []FieldError {
	if _, err := ParseDeviceKey(d.PublicKey); err != nil {
		return []FieldError{{Field: "public_key", Rule: "p256", Message: "expected an EC P-256 public key as base64 of its SubjectPublicKeyInfo"}}
	}
	return nil
}

// ParseDeviceKey reads a device key: base64 (standard or URL, padded or
// not) of a DER SubjectPublicKeyInfo of an EC P-256 key.
func ParseDeviceKey(s string) (*ecdsa.PublicKey, error) {
	var der []byte
	var err error
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if der, err = enc.DecodeString(s); err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	pub, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	k, ok := pub.(*ecdsa.PublicKey)
	if !ok || k.Curve != elliptic.P256() {
		return nil, errNotP256
	}
	return k, nil
}

type notP256 struct{}

func (notP256) Error() string { return "not an EC P-256 key" }

var errNotP256 error = notP256{}
