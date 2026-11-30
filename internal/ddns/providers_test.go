package ddns

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"

	"github.com/noahzmr/testudo/internal/model"
)

// recorded is one request as the fake provider saw it.
type recorded struct {
	Method, Path, Query, Auth, ContentType, Body string
	Header                                       http.Header
}

// fake is a recorded provider: it keeps every request and answers with
// the function given.
type fake struct {
	mu   sync.Mutex
	reqs []recorded
	srv  *httptest.Server
}

func newFake(t *testing.T, answer func(r *http.Request, body string) (int, string)) *fake {
	t.Helper()
	f := &fake{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.reqs = append(f.reqs, recorded{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Auth: r.Header.Get("Authorization"),
			ContentType: r.Header.Get("Content-Type"), Body: string(b), Header: r.Header.Clone()})
		f.mu.Unlock()
		code, text := answer(r, string(b))
		w.WriteHeader(code)
		_, _ = io.WriteString(w, text)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fake) all() []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recorded(nil), f.reqs...)
}

const secret = "s3cr3t-T0ken/+="

var (
	v4 = netip.MustParseAddr("198.51.100.7")
	v6 = netip.MustParseAddr("2001:db8::7")
)

func client(f *fake) *Client {
	return &Client{HTTP: f.srv.Client(), UserAgent: "Testudo/test"}
}

func noSecret(t *testing.T, a Answer) {
	t.Helper()
	if strings.Contains(a.Text, secret) || strings.Contains(a.Text, "s3cr3t") {
		t.Fatalf("the answer holds the secret: %q", a.Text)
	}
}

func basic(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

func TestDyndns2Request(t *testing.T) {
	f := newFake(t, func(*http.Request, string) (int, string) { return 200, "good 198.51.100.7\ngood 198.51.100.7" })
	e := &model.DynamicDNS{Provider: "dyndns2", Server: f.srv.URL + "/nic/update?system=dyndns", Hostnames: []string{"home.example.org.", "nas.example.org"}}
	a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4, V6: v6}, Username: "alice", Secret: secret})
	if a.Class != Good {
		t.Fatalf("answer %+v", a)
	}
	r := f.all()
	if len(r) != 1 {
		t.Fatalf("%d requests", len(r))
	}
	if r[0].Method != "GET" || r[0].Path != "/nic/update" || r[0].Auth != basic("alice", secret) || r[0].Header.Get("User-Agent") != "Testudo/test" {
		t.Fatalf("request %+v", r[0])
	}
	// Each name as written: the trailing dot of the first stays.
	if want := "hostname=home.example.org.%2Cnas.example.org&myip=198.51.100.7%2C2001%3Adb8%3A%3A7&system=dyndns"; r[0].Query != want {
		t.Fatalf("query %q, want %q", r[0].Query, want)
	}
}

func TestDyndns2Answers(t *testing.T) {
	for _, c := range []struct {
		code int
		body string
		want Class
	}{
		{200, "good 198.51.100.7", Good},
		{200, "nochg 198.51.100.7", NoChange},
		{200, "good 1.2.3.4\nnochg 1.2.3.4", Good},
		{200, "badauth", Stop},
		{401, "badauth", Stop},
		{200, "nohost", Stop},
		{200, "notfqdn", Stop},
		{200, "abuse", Stop},
		{200, "!donator", Stop},
		{200, "good 1.2.3.4\nnohost", Stop},
		{200, "911", Retry},
		{200, "dnserr", Retry},
		{200, "something else", Retry},
		{401, "", Stop},
		{403, "", Stop},
		{500, "oops", Retry},
		{502, "", Retry},
	} {
		f := newFake(t, func(*http.Request, string) (int, string) { return c.code, c.body })
		e := &model.DynamicDNS{Provider: "dyndns2", Server: f.srv.URL + "/nic/update", Hostnames: []string{"a.example.org"}}
		a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Username: "u", Secret: secret})
		if a.Class != c.want {
			t.Errorf("%d %q: %s, want %s", c.code, c.body, a.Class, c.want)
		}
		noSecret(t, a)
	}
}

func TestDuckDNS(t *testing.T) {
	answer := "OK\n198.51.100.7\n\nUPDATED"
	f := newFake(t, func(*http.Request, string) (int, string) { return 200, answer })
	e := &model.DynamicDNS{Provider: "duckdns", Server: f.srv.URL, Hostnames: []string{"myhome.duckdns.org", "other.duckdns.org"}}
	a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Secret: secret})
	if a.Class != Good {
		t.Fatalf("%+v", a)
	}
	noSecret(t, a)
	r := f.all()[0]
	if r.Method != "GET" || r.Path != "/update" || r.Auth != "" {
		t.Fatalf("%+v", r)
	}
	if want := "domains=myhome%2Cother&ip=198.51.100.7&token=s3cr3t-T0ken%2F%2B%3D&verbose=true"; r.Query != want {
		t.Fatalf("query %q, want %q", r.Query, want)
	}
	for body, want := range map[string]Class{"OK\n198.51.100.7\n\nNOCHANGE": NoChange, "KO": Stop, "": Retry} {
		answer = body
		if a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Secret: secret}); a.Class != want {
			t.Errorf("%q: %s, want %s", body, a.Class, want)
		}
	}
	// A failed request names no URL: DuckDNS's carries the token.
	dead := &model.DynamicDNS{Provider: "duckdns", Server: "http://127.0.0.1:1", Hostnames: []string{"x.duckdns.org"}}
	a = (&Client{HTTP: &http.Client{Timeout: time.Second}}).Update(context.Background(), Request{Entry: dead, Addrs: Addrs{V4: v4}, Secret: secret})
	if a.Class != Retry {
		t.Fatalf("%+v", a)
	}
	noSecret(t, a)
}

func TestCloudflare(t *testing.T) {
	var existing []cfRecord
	f := newFake(t, func(r *http.Request, body string) (int, string) {
		if r.Header.Get("Authorization") != "Bearer "+secret {
			return 403, `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/zones":
			return 200, `{"success":true,"result":[{"id":"z1"}]}`
		case r.Method == "GET" && r.URL.Path == "/zones/z1/dns_records":
			b, _ := json.Marshal(existing)
			return 200, `{"success":true,"result":` + string(b) + `}`
		case r.Method == "POST" || r.Method == "PATCH":
			return 200, `{"success":true,"result":{}}`
		}
		return 404, `{"success":false}`
	})
	e := &model.DynamicDNS{Provider: "cloudflare", Server: f.srv.URL, Zone: "example.org", Hostnames: []string{"home.example.org"}, TTL: 120}
	req := Request{Entry: e, Addrs: Addrs{V4: v4}, Secret: secret}
	// No record yet: one is created.
	if a := client(f).Update(context.Background(), req); a.Class != Good {
		t.Fatalf("%+v", a)
	}
	r := f.all()
	if len(r) != 3 || r[0].Query != "name=example.org" || r[1].Query != "type=A&name=home.example.org" || r[2].Method != "POST" || r[2].Path != "/zones/z1/dns_records" {
		t.Fatalf("%+v", r)
	}
	if r[2].ContentType != "application/json" || r[2].Body != `{"type":"A","name":"home.example.org","content":"198.51.100.7","ttl":120,"proxied":false}` {
		t.Fatalf("body %s", r[2].Body)
	}
	// A record with another address: patched, proxied kept.
	existing = []cfRecord{{ID: "r1", Type: "A", Name: "home.example.org", Content: "192.0.2.1", TTL: 120, Proxied: true}}
	if a := client(f).Update(context.Background(), req); a.Class != Good {
		t.Fatalf("%+v", a)
	}
	r = f.all()
	if last := r[len(r)-1]; last.Method != "PATCH" || last.Path != "/zones/z1/dns_records/r1" || !strings.Contains(last.Body, `"proxied":true`) {
		t.Fatalf("%+v", last)
	}
	// Right already: nothing written.
	existing[0].Content = "198.51.100.7"
	n := len(f.all())
	if a := client(f).Update(context.Background(), req); a.Class != NoChange || len(f.all()) != n+2 {
		t.Fatalf("%+v, %d requests", a, len(f.all())-n)
	}
	// A wrong token stops.
	bad := req
	bad.Secret = "wrong"
	if a := client(f).Update(context.Background(), bad); a.Class != Stop {
		t.Fatalf("%+v", a)
	}
}

func TestDeSEC(t *testing.T) {
	code := 200
	f := newFake(t, func(*http.Request, string) (int, string) { return code, "[]" })
	e := &model.DynamicDNS{Provider: "desec", Server: f.srv.URL, Zone: "example.dedyn.io", Hostnames: []string{"example.dedyn.io", "www.example.dedyn.io"}, Family: "both"}
	a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4, V6: v6}, Secret: secret})
	if a.Class != Good {
		t.Fatalf("%+v", a)
	}
	r := f.all()[0]
	if r.Method != "PATCH" || r.Path != "/domains/example.dedyn.io/rrsets/" || r.Auth != "Token "+secret {
		t.Fatalf("%+v", r)
	}
	want := `[{"subname":"","type":"A","ttl":3600,"records":["198.51.100.7"]},{"subname":"","type":"AAAA","ttl":3600,"records":["2001:db8::7"]},` +
		`{"subname":"www","type":"A","ttl":3600,"records":["198.51.100.7"]},{"subname":"www","type":"AAAA","ttl":3600,"records":["2001:db8::7"]}]`
	if r.Body != want {
		t.Fatalf("body %s", r.Body)
	}
	for c, want := range map[int]Class{401: Stop, 403: Stop, 404: Stop, 429: Retry, 500: Retry} {
		code = c
		if a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Secret: secret}); a.Class != want {
			t.Errorf("HTTP %d: %s, want %s", c, a.Class, want)
		}
	}
}

// tsigServer is an authoritative server for RFC 2136 that checks TSIG and
// records the updates.
func tsigServer(t *testing.T, key, secretB64 string, rcode int) (addr string, got func() []*dns.Msg) {
	t.Helper()
	var mu sync.Mutex
	var msgs []*dns.Msg
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &dns.Server{Listener: l, MsgAcceptFunc: func(dns.Header) dns.MsgAcceptAction { return dns.MsgAccept }, TsigSecret: map[string]string{key: secretB64}, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, m *dns.Msg) {
		out := new(dns.Msg)
		out.SetReply(m)
		if m.IsTsig() == nil || w.TsigStatus() != nil {
			out.Rcode = dns.RcodeNotAuth
		} else {
			mu.Lock()
			msgs = append(msgs, m)
			mu.Unlock()
			out.Rcode = rcode
			out.SetTsig(key, dns.HmacSHA256, 300, time.Now().Unix())
		}
		_ = w.WriteMsg(out)
	})}
	go func() { _ = srv.ActivateAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown() })
	return l.Addr().String(), func() []*dns.Msg { mu.Lock(); defer mu.Unlock(); return append([]*dns.Msg(nil), msgs...) }
}

func TestRFC2136(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	addr, got := tsigServer(t, "ddns-key.", key, dns.RcodeSuccess)
	e := &model.DynamicDNS{Provider: "rfc2136", Server: addr, Zone: "example.org", Hostnames: []string{"home.example.org"}, TTL: 90}
	a := (&Client{}).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4, V6: v6}, Username: "ddns-key", Secret: key})
	if a.Class != Good {
		t.Fatalf("%+v", a)
	}
	m := got()
	if len(m) != 1 || m[0].Opcode != dns.OpcodeUpdate || m[0].Question[0].Name != "example.org." {
		t.Fatalf("%v", m)
	}
	var lines []string
	for _, rr := range m[0].Ns {
		lines = append(lines, strings.Join(strings.Fields(rr.String()), " "))
	}
	want := []string{
		"home.example.org. 0 CLASS255 A", "home.example.org. 90 IN A 198.51.100.7",
		"home.example.org. 0 CLASS255 AAAA", "home.example.org. 90 IN AAAA 2001:db8::7",
	}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("update section\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if m[0].IsTsig() == nil || m[0].IsTsig().Algorithm != dns.HmacSHA256 {
		t.Fatal("not signed with hmac-sha256")
	}
	// A wrong key is refused by the server: stop.
	wrong := base64.StdEncoding.EncodeToString([]byte("another-key-another-key-another!!"))
	if a := (&Client{}).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Username: "ddns-key", Secret: wrong}); a.Class != Stop {
		t.Fatalf("wrong key: %+v", a)
	}
	// REFUSED stops, SERVFAIL is retried.
	for rc, want := range map[int]Class{dns.RcodeRefused: Stop, dns.RcodeServerFailure: Retry} {
		addr, _ := tsigServer(t, "ddns-key.", key, rc)
		e2 := *e
		e2.Server = addr
		if a := (&Client{}).Update(context.Background(), Request{Entry: &e2, Addrs: Addrs{V4: v4}, Username: "ddns-key", Secret: key}); a.Class != want {
			t.Errorf("rcode %s: %s, want %s", dns.RcodeToString[rc], a.Class, want)
		}
	}
	// A credential that is not a TSIG key stops before anything is sent.
	if a := (&Client{}).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Username: "ddns-key", Secret: "not base64!"}); a.Class != Stop {
		t.Fatalf("%+v", a)
	}
}

func TestCustomProvider(t *testing.T) {
	answer, code := "status=ok", 200
	f := newFake(t, func(*http.Request, string) (int, string) { return code, answer })
	e := &model.DynamicDNS{
		Provider: "custom", Hostnames: []string{"a.example.org", "b.example.org"},
		CustomMethod: "POST", CustomURL: f.srv.URL + "/v1/{hostname}/update?ip={ip}&user={username}",
		CustomHeaders:      map[string]string{"Authorization": "Bearer {secret}", "X-Addr": "{ipv4}/{ipv6}"},
		CustomBody:         `{"name":"{hostname}","a":"{ipv4}","aaaa":"{ipv6}"}`,
		CustomSuccess:      "200-204",
		CustomSuccessMatch: `status=(ok|nochg)`,
		CustomStop:         `(?i)forbidden|unknown host`,
	}
	req := Request{Entry: e, Addrs: Addrs{V4: v4, V6: v6}, Username: "bob smith", Secret: secret}
	a := client(f).Update(context.Background(), req)
	if a.Class != Good {
		t.Fatalf("%+v", a)
	}
	r := f.all()
	if len(r) != 2 {
		t.Fatalf("one request per name, got %d", len(r))
	}
	if r[0].Method != "POST" || r[0].Path != "/v1/a.example.org/update" || r[0].Query != "ip=198.51.100.7&user=bob+smith" {
		t.Fatalf("%+v", r[0])
	}
	if r[0].Auth != "Bearer "+secret || r[0].Header.Get("X-Addr") != "198.51.100.7/2001:db8::7" {
		t.Fatalf("headers %v", r[0].Header)
	}
	if r[1].Body != `{"name":"b.example.org","a":"198.51.100.7","aaaa":"2001:db8::7"}` {
		t.Fatalf("body %s", r[1].Body)
	}
	for _, c := range []struct {
		code int
		body string
		want Class
	}{
		{200, "status=nochg", Good},
		{200, "status=fail", Retry},
		{202, "status=ok", Good},
		{205, "status=ok", Retry},
		{200, "Unknown host", Stop},
		{401, "status=ok", Stop},
		{403, "", Stop},
		{500, "", Retry},
	} {
		code, answer = c.code, c.body
		a := client(f).Update(context.Background(), req)
		if a.Class != c.want {
			t.Errorf("%d %q: %s, want %s", c.code, c.body, a.Class, c.want)
		}
		noSecret(t, a)
	}
	// An answer that echoes the secret and the user does not keep them.
	code, answer = 400, "bad token "+secret+" for bob smith"
	a = client(f).Update(context.Background(), req)
	noSecret(t, a)
	if strings.Contains(a.Text, "bob smith") {
		t.Fatalf("the user name is kept: %q", a.Text)
	}
	// Without {hostname} the names go in one request.
	e.CustomURL = f.srv.URL + "/all?ip={ip}"
	e.CustomBody, e.CustomHeaders = "", nil
	code, answer = 200, "status=ok"
	n := len(f.all())
	client(f).Update(context.Background(), req)
	if len(f.all()) != n+1 {
		t.Fatalf("%d requests", len(f.all())-n)
	}
}

func TestExpand(t *testing.T) {
	v := Vars{Hostname: "h.example.org", IPv4: "192.0.2.1", Username: "a b", Secret: "x&y=z"}
	if got := ExpandURL("https://p/{hostname}/x?u={username}&p={secret}&ip={ip}&six={ipv6}", v); got != "https://p/h.example.org/x?u=a+b&p=x%26y%3Dz&ip=192.0.2.1&six=" {
		t.Fatal(got)
	}
	if got := Expand("{ip} {unknown}", Vars{IPv6: "2001:db8::1"}, nil); got != "2001:db8::1 {unknown}" {
		t.Fatal(got)
	}
}

// The custom provider's {basic}: HTTP basic authentication from the
// credential, as a service like dyndns.exanio.cloud takes it with curl -u;
// an answer that echoes it has it removed.
func TestCustomBasic(t *testing.T) {
	enc := base64.StdEncoding.EncodeToString([]byte("nz:" + secret))
	f := newFake(t, func(*http.Request, string) (int, string) { return 200, "good, you sent " + enc })
	e := &model.DynamicDNS{
		Provider: "custom", Hostnames: []string{"home.example.org."},
		CustomURL:     f.srv.URL + "/nic/update?hostname={hostname}&myip={ip}",
		CustomHeaders: map[string]string{"Authorization": "Basic {basic}"},
	}
	a := client(f).Update(context.Background(), Request{Entry: e, Addrs: Addrs{V4: v4}, Username: "nz", Secret: secret})
	if a.Class != Good {
		t.Fatalf("%+v", a)
	}
	r := f.all()
	if len(r) != 1 || r[0].Auth != basic("nz", secret) || r[0].Query != "hostname=home.example.org.&myip=198.51.100.7" {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(a.Text, enc) {
		t.Fatalf("the answer holds the credentials: %q", a.Text)
	}
	if BasicAuth("", "") != "" {
		t.Fatal("no credential, no {basic}")
	}
}

func TestCustomValidation(t *testing.T) {
	base := func() *model.DynamicDNS {
		return &model.DynamicDNS{Provider: "custom", Hostnames: []string{"a.example.org"}, Credential: model.Ref[model.Credential]{ID: "c"},
			Interface: model.Ref[model.Interface]{ID: "i"}, CustomURL: "https://api.example/{hostname}?ip={ip}"}
	}
	rules := func(e *model.DynamicDNS) string {
		var out []string
		for _, f := range e.Rules() {
			out = append(out, f.Field+":"+f.Rule)
		}
		return strings.Join(out, ",")
	}
	if got := rules(base()); got != "" {
		t.Fatalf("a good entry: %s", got)
	}
	for name, c := range map[string]struct {
		mut  func(*model.DynamicDNS)
		want string
	}{
		"unknown placeholder": {func(e *model.DynamicDNS) { e.CustomBody = "{password}" }, "custom_body:placeholder"},
		"header placeholder":  {func(e *model.DynamicDNS) { e.CustomHeaders = map[string]string{"X-K": "{token}"} }, "custom_headers.X-K:placeholder"},
		"plain http public":   {func(e *model.DynamicDNS) { e.CustomURL = "http://api.example/u?ip={ip}" }, "custom_url:url"},
		"plain http private":  {func(e *model.DynamicDNS) { e.CustomURL = "http://192.168.1.5/u?ip={ip}" }, ""},
		"secret over http":    {func(e *model.DynamicDNS) { e.CustomURL = "http://10.0.0.5/u?k={secret}" }, "custom_url:secret_in_clear"},
		"basic over http":     {func(e *model.DynamicDNS) { e.CustomURL = "http://10.0.0.5/u?a={basic}" }, "custom_url:secret_in_clear"},
		"basic in a header":   {func(e *model.DynamicDNS) { e.CustomHeaders = map[string]string{"Authorization": "Basic {basic}"} }, ""},
		"host placeholder":    {func(e *model.DynamicDNS) { e.CustomURL = "https://{hostname}/u" }, "custom_url:url"},
		"bad codes":           {func(e *model.DynamicDNS) { e.CustomSuccess = "2xx" }, "custom_success:codes"},
		"bad stop":            {func(e *model.DynamicDNS) { e.CustomStop = "(" }, "custom_stop:regexp"},
		"bad match":           {func(e *model.DynamicDNS) { e.CustomSuccessMatch = "[" }, "custom_success_match:regexp"},
	} {
		e := base()
		c.mut(e)
		if got := rules(e); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestRedact(t *testing.T) {
	got := Redact("a "+secret+" b s3cr3t-T0ken%2F%2B%3D c", secret)
	if strings.Contains(got, "s3cr3t") {
		t.Fatal(got)
	}
}

func TestPresets(t *testing.T) {
	p, err := Presets("")
	if err != nil || len(p) < 8 {
		t.Fatalf("%v %d", err, len(p))
	}
	for _, x := range p {
		e := &model.DynamicDNS{Provider: "dyndns2", Server: x.Server, Hostnames: []string{"a.example.org"}, Credential: model.Ref[model.Credential]{ID: "c"}, Interface: model.Ref[model.Interface]{ID: "i"}}
		if r := e.Rules(); len(r) > 0 || x.ID == "" || x.Label == "" {
			t.Errorf("preset %s: %v", x.ID, r)
		}
	}
	// The node's own file replaces the list.
	path := t.TempDir() + "/p.json"
	if err := writeFile(path, `{"presets":[{"id":"x","label":"X","server":"https://x.example/nic/update"}]}`); err != nil {
		t.Fatal(err)
	}
	if p, err := Presets(path); err != nil || len(p) != 1 || p[0].ID != "x" {
		t.Fatalf("%v %v", p, err)
	}
	if p, err := Presets(t.TempDir() + "/none.json"); err != nil || len(p) < 8 {
		t.Fatalf("a missing file is the shipped list: %v", err)
	}
}

func TestFromInterface(t *testing.T) {
	a, warn := FromInterface([]string{"fe80::1/64", "100.70.1.2/10", "fd00::5/64", "2001:db8::9/64"}, "both")
	if a.String() != "100.70.1.2,2001:db8::9" || !strings.Contains(warn, "carrier-grade") {
		t.Fatalf("%s %q", a, warn)
	}
	a, warn = FromInterface([]string{"198.51.100.7/32", "2001:db8::9/64"}, "")
	if a.String() != "198.51.100.7" || warn != "" {
		t.Fatalf("%s %q", a, warn)
	}
	a, _ = FromInterface([]string{"198.51.100.7/32"}, "ipv6")
	if !a.Empty() {
		t.Fatal(a)
	}
}

func TestLookup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "  203.0.113.9\n") }))
	defer srv.Close()
	a, err := Lookup(context.Background(), srv.URL, "tcp4", 5*time.Second)
	if err != nil || a.String() != "203.0.113.9" {
		t.Fatalf("%s %v", a, err)
	}
}

func writeFile(path, s string) error { return os.WriteFile(path, []byte(s), 0o600) }
