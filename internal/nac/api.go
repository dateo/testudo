package nac

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

// The decision API (R4): FreeRADIUS's rest module calls it over a UNIX
// socket with the request's attributes as JSON. A 200 with attributes
// accepts with them; 204 accepts as is; 401 refuses (rlm_rest reads it as
// reject in authorize/authenticate and as invalid in post-auth and
// accounting; the rendered unlang treats both as Testudo's refusal). 5xx,
// a timeout or no answer is "no decision": the site's fail mode.

// Accounting is one accounting report.
type Accounting struct {
	Status    string // Start, Interim-Update, Stop, Accounting-On, Accounting-Off
	SessionID string
	Client    string
	NASAddr   netip.Addr
	User      string
	MAC       string
	Framed    netip.Addr
	Port      string
	SSID      string
	Interval  time.Duration // Acct-Interim-Interval
	Class     []string      // Class attributes (groups, for accounting-only clients)
	FilterID  []string
	Time      time.Time
}

// CertCheck is the client certificate during the handshake.
type CertCheck struct {
	Client  string
	MAC     string
	User    string
	Cert    Cert
	Depth   int
	NASAddr netip.Addr
}

// API serves the decision API.
type API struct {
	// Plan is the current plan; nil while there is none (then every call
	// answers 503: no decision).
	Plan func() *Plan
	Env  Env
	// Record keeps a decision (the log, sessions, Monitor counts).
	Record func(Request, Decision)
	// Account takes an accounting report; an error makes FreeRADIUS keep
	// and replay it.
	Account func(Accounting) error
	// Password checks a password inside a TTLS tunnel (the directory).
	Password func(ctx context.Context, user, password string) error
	// Cert refuses a certificate (revoked, bound to another endpoint):
	// a reason, or "" to let it through.
	Cert func(CertCheck) string
}

// Handler is the API's HTTP handler.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/post-auth", a.postAuth)
	mux.HandleFunc("POST /v1/authenticate", a.authenticate)
	mux.HandleFunc("POST /v1/accounting", a.accounting)
	mux.HandleFunc("POST /v1/cert", a.cert)
	return mux
}

// Listen serves the API on a UNIX socket that only the owner and its group
// (testudo-radius) may use.
func (a *API) Listen(ctx context.Context, path string) error {
	os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	if err := os.Chmod(path, 0o660); err != nil {
		l.Close()
		return err
	}
	srv := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 2 * time.Second, WriteTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	err = srv.Serve(l)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// attrs reads rlm_rest's JSON body: {"Name":{"type":…,"value":[…]}}.
type attrs map[string][]string

func readAttrs(r *http.Request) (attrs, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var body map[string]struct {
		Value []any `json:"value"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	out := attrs{}
	for k, v := range body {
		for _, x := range v.Value {
			switch t := x.(type) {
			case string:
				out[k] = append(out[k], t)
			case float64:
				out[k] = append(out[k], strconv.FormatFloat(t, 'f', -1, 64))
			default:
				b, _ := json.Marshal(t)
				out[k] = append(out[k], string(b))
			}
		}
	}
	return out, nil
}

func (a attrs) get(names ...string) string {
	for _, n := range names {
		if v := a[n]; len(v) > 0 && v[0] != "" {
			return v[0]
		}
	}
	return ""
}

func (a attrs) addr(name string) netip.Addr {
	ip, _ := netip.ParseAddr(a.get(name))
	return ip
}

func (a attrs) cert() Cert {
	// During the handshake FreeRADIUS sets TLS-Client-Cert-*; post-auth
	// reads the same names copied from the session (see the site).
	return Cert{
		CN:     a.get("TLS-Client-Cert-Common-Name"),
		Issuer: a.get("TLS-Client-Cert-Issuer"),
		Serial: strings.ToLower(a.get("TLS-Client-Cert-Serial")),
		UPN:    a.get("TLS-Client-Cert-Subject-Alt-Name-Upn"),
		DNS:    a.get("TLS-Client-Cert-Subject-Alt-Name-Dns"),
		Email:  a.get("TLS-Client-Cert-Subject-Alt-Name-Email"),
	}
}

// ssid is the network name at the end of Called-Station-Id
// ("AA-BB-CC-DD-EE-FF:Corp").
func ssid(called string) string {
	if i := strings.LastIndex(called, ":"); i >= 0 && i >= 12 {
		return called[i+1:]
	}
	return ""
}

func (a attrs) request() Request {
	mac := NormalizeMAC(a.get("Testudo-MAC"))
	if mac == "" {
		mac = NormalizeMAC(a.get("Calling-Station-Id"))
	}
	return Request{
		Client: a.get("Testudo-Client"), NASAddr: a.addr("NAS-IP-Address"),
		User: a.get("User-Name"), Inner: a.get("Testudo-Inner-User"), MAC: mac,
		Port: a.get("NAS-Port-Id"), SSID: ssid(a.get("Called-Station-Id")),
		EAPType: a.get("EAP-Type"), Cert: a.cert(), Time: time.Now(),
	}
}

func (a *API) plan(w http.ResponseWriter) *Plan {
	var p *Plan
	if a.Plan != nil {
		p = a.Plan()
	}
	if p == nil {
		http.Error(w, "no plan", http.StatusServiceUnavailable)
	}
	return p
}

func (a *API) postAuth(w http.ResponseWriter, r *http.Request) {
	in, err := readAttrs(r)
	if err != nil {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}
	p := a.plan(w)
	if p == nil {
		return
	}
	req := in.request()
	// MAB carries no EAP-Type; an EAP request without one is not MAB.
	if req.EAPType == "" && in.get("EAP-Message") != "" {
		req.EAPType = "unknown"
	}
	d := p.Decide(req, a.Env)
	if a.Record != nil {
		a.Record(req, d)
	}
	if !d.Accept {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	reply := map[string]any{"control:Testudo-Decision": "accept"}
	if d.Role != "" {
		reply["control:Testudo-Reason"] = "role " + d.Role
	}
	for _, at := range d.Attrs {
		key := "reply:" + at.Name
		if prev, ok := reply[key]; ok {
			// Several values of one attribute: a list, added one by one.
			vals := []any{prev}
			if m, ok := prev.(map[string]any); ok {
				vals = m["value"].([]any)
			}
			reply[key] = map[string]any{"op": "+=", "value": append(vals, at.Value)}
			continue
		}
		reply[key] = at.Value
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reply)
}

func (a *API) authenticate(w http.ResponseWriter, r *http.Request) {
	in, err := readAttrs(r)
	if err != nil || a.Password == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 900*time.Millisecond)
	defer cancel()
	if err := a.Password(ctx, in.get("User-Name"), in.get("User-Password")); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "directory timeout", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) accounting(w http.ResponseWriter, r *http.Request) {
	in, err := readAttrs(r)
	if err != nil {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}
	rep := Accounting{Status: in.get("Acct-Status-Type"), SessionID: in.get("Acct-Session-Id"),
		Client: in.get("Testudo-Client"), NASAddr: in.addr("NAS-IP-Address"), User: in.get("User-Name"),
		MAC: NormalizeMAC(in.get("Testudo-MAC", "Calling-Station-Id")), Framed: in.addr("Framed-IP-Address"),
		Port: in.get("NAS-Port-Id"), SSID: ssid(in.get("Called-Station-Id")),
		Class: in["Class"], FilterID: in["Filter-Id"], Time: time.Now()}
	if s := in.get("Acct-Interim-Interval"); s != "" {
		if d, err := time.ParseDuration(s + "s"); err == nil {
			rep.Interval = d
		}
	}
	if a.Account != nil {
		if err := a.Account(rep); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) cert(w http.ResponseWriter, r *http.Request) {
	in, err := readAttrs(r)
	if err != nil {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}
	if a.Cert == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	c := CertCheck{Client: in.get("Testudo-Client"), MAC: NormalizeMAC(in.get("Testudo-MAC", "Calling-Station-Id")),
		User: in.get("User-Name"), Cert: in.cert(), NASAddr: in.addr("NAS-IP-Address")}
	if why := a.Cert(c); why != "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
