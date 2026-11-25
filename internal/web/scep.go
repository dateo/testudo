package web

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/noahzmr/testudo/internal/engine"
)

// scepEngine is what SCEP needs from the engine.
type scepEngine interface {
	NACSCEPCACert() ([]byte, error)
	NACSCEP(ctx context.Context, body []byte) ([]byte, error)
}

func (s *Server) handleSCEP(w http.ResponseWriter, r *http.Request) {
	scepHandler(s.Engine)(w, r)
}

// scepHandler answers SCEP (RFC 8894 §4): GetCACaps, GetCACert and
// PKIOperation, the last by POST (the body) or GET (base64 in message).
// The one-time enrolment code is the challenge password; the answer to a
// request is always a signed CertRep, a refusal included.
func scepHandler(eng scepEngine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch op := q.Get("operation"); {
		case op == "GetCACaps" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, engine.NACSCEPCaps)
		case op == "GetCACert" && r.Method == http.MethodGet:
			p7, err := eng.NACSCEPCACert()
			if err != nil {
				slog.Warn("scep: no authority", "err", err)
				http.Error(w, "no authority", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/x-x509-ca-ra-cert")
			w.Write(p7)
		case op == "PKIOperation" && (r.Method == http.MethodPost || r.Method == http.MethodGet):
			var body []byte
			if r.Method == http.MethodPost {
				body, _ = io.ReadAll(io.LimitReader(r.Body, 64<<10))
			} else {
				// A '+' left unescaped in the query arrives as a space.
				m := strings.ReplaceAll(q.Get("message"), " ", "+")
				var err error
				if body, err = base64.StdEncoding.DecodeString(m); err != nil {
					http.Error(w, "message is not base64", http.StatusBadRequest)
					return
				}
			}
			if len(body) == 0 {
				http.Error(w, "no request", http.StatusBadRequest)
				return
			}
			rep, err := eng.NACSCEP(r.Context(), body)
			if err != nil {
				http.Error(w, "not a SCEP request for this authority", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/x-pki-message")
			w.Write(rep)
		default:
			http.Error(w, "operation: GetCACaps, GetCACert or PKIOperation", http.StatusBadRequest)
		}
	}
}
