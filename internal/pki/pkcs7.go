package pki

import (
	"encoding/asn1"
	"errors"
)

// CertsOnly encodes certificates (DER) as a degenerate PKCS#7 SignedData
// with no signers (RFC 2315 "certs-only"): what EST (RFC 7030) answers
// for cacerts and simpleenroll.
func CertsOnly(ders ...[]byte) ([]byte, error) {
	if len(ders) == 0 {
		return nil, errors.New("pki: no certificate")
	}
	var certs []asn1.RawValue
	for _, d := range ders {
		certs = append(certs, asn1.RawValue{FullBytes: d})
	}
	type contentInfo struct {
		ContentType asn1.ObjectIdentifier
	}
	type signedData struct {
		Version          int
		DigestAlgorithms []asn1.RawValue `asn1:"set"`
		ContentInfo      contentInfo
		Certificates     []asn1.RawValue `asn1:"optional,tag:0,set"`
		SignerInfos      []asn1.RawValue `asn1:"set"`
	}
	sd, err := asn1.Marshal(signedData{Version: 1, DigestAlgorithms: []asn1.RawValue{},
		ContentInfo:  contentInfo{ContentType: asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}},
		Certificates: certs, SignerInfos: []asn1.RawValue{}})
	if err != nil {
		return nil, err
	}
	// The content is [0] EXPLICIT: a RawValue with FullBytes would be
	// written as it is, so the wrapper is spelled out.
	type outer struct {
		ContentType asn1.ObjectIdentifier
		Content     asn1.RawValue
	}
	return asn1.Marshal(outer{ContentType: asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2},
		Content: asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: sd}})
}
