package web

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type fakeSCEP struct{ got []byte }

func (f *fakeSCEP) NACSCEPCACert() ([]byte, error) { return []byte("p7"), nil }
func (f *fakeSCEP) NACSCEP(_ context.Context, body []byte) ([]byte, error) {
	f.got = body
	if string(body) == "junk" {
		return nil, errors.New("not SCEP")
	}
	return []byte("rep"), nil
}

// TestSCEPHandler: the three operations, PKIOperation by POST and by GET
// (base64, a '+' arriving as a space), and what is refused.
func TestSCEPHandler(t *testing.T) {
	f := &fakeSCEP{}
	h := scepHandler(f)
	do := func(method, query string, body []byte) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(method, "/cgi-bin/pkiclient.exe?"+query, bytes.NewReader(body)))
		return w
	}
	if w := do("GET", "operation=GetCACaps", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "POSTPKIOperation") {
		t.Fatalf("GetCACaps: %d %q", w.Code, w.Body)
	}
	if w := do("GET", "operation=GetCACert", nil); w.Header().Get("Content-Type") != "application/x-x509-ca-ra-cert" || w.Body.String() != "p7" {
		t.Fatalf("GetCACert: %q %q", w.Header().Get("Content-Type"), w.Body)
	}
	if w := do("POST", "operation=PKIOperation", []byte("req")); w.Code != 200 || string(f.got) != "req" || w.Header().Get("Content-Type") != "application/x-pki-message" {
		t.Fatalf("POST PKIOperation: %d %q", w.Code, f.got)
	}
	msg := []byte{0xfb, 0xef, 0xff} // base64 "++//"
	enc := base64.StdEncoding.EncodeToString(msg)
	if w := do("GET", "operation=PKIOperation&message="+strings.ReplaceAll(url.QueryEscape(enc), "%2B", "+"), nil); w.Code != 200 || !bytes.Equal(f.got, msg) {
		t.Fatalf("GET PKIOperation: %d %x", w.Code, f.got)
	}
	for _, c := range []struct{ method, query string }{
		{"POST", "operation=GetCACaps"},
		{"GET", "operation=Unknown"},
		{"GET", "operation=PKIOperation&message=%%%"},
	} {
		if w := do(c.method, c.query, nil); w.Code != http.StatusBadRequest {
			t.Fatalf("%s %s: %d", c.method, c.query, w.Code)
		}
	}
	if w := do("POST", "operation=PKIOperation", []byte("junk")); w.Code != http.StatusBadRequest {
		t.Fatalf("junk: %d", w.Code)
	}
}
