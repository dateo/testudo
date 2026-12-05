// Package v3 renders FreeRADIUS 3.2's configuration (ADR R2 in
// docs/decisions/0026-nac.md). It is the only place that knows unlang and
// the 3.2 file layout. Rendering is pure and deterministic; the golden
// files in testdata are the contract, and radstage checks every result
// with "radiusd -XC" before it is used.
package v3

import (
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"

	"github.com/dateo/testudo/internal/radrender"
)

// Renderer renders for FreeRADIUS 3.2.
type Renderer struct{}

// New returns the 3.2 renderer.
func New() radrender.Renderer { return Renderer{} }

// Version is the release series.
func (Renderer) Version() string { return "3.2" }

// Run directory the systemd unit creates (RuntimeDirectory).
const runDir = "/run/testudo-radius"

// Render renders one node's configuration.
func (Renderer) Render(in radrender.Input) (radrender.Files, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.AuthPort == 0 {
		in.AuthPort = 1812
	}
	if in.AcctPort == 0 {
		in.AcctPort = 1813
	}
	if len(in.Listen) == 0 {
		in.Listen = []string{"*"}
	}
	if in.TLS.MinVersion == "" {
		in.TLS.MinVersion = "1.2"
	}
	if in.Threads == 0 {
		in.Threads = 32
	}
	files := radrender.Files{}
	put := func(path, body string) { files[path] = radrender.File{Data: []byte(body), Mode: 0o640} }
	secret := func(path, body string) {
		files[path] = radrender.File{Data: []byte(body), Mode: 0o640, Secret: true}
	}

	put("radiusd.conf", radiusdConf(in))
	put("dictionary", dictionary)
	secret("clients.conf", clientsConf(in))
	put("mods-enabled/always", modsAlways)
	put("mods-enabled/expr", "expr {\n}\n")
	put("mods-enabled/utf8", "utf8 {\n}\n")
	put("mods-enabled/attr_filter", attrFilterMod)
	put("mods-config/attr_filter/access_reject", attrFilterReject)
	put("mods-enabled/rest", restMod(in))
	put("mods-enabled/linelog", linelogMod)
	put("mods-enabled/detail", detailMod)
	put("policy.d/testudo", policies(in))
	put("sites-enabled/default", defaultSite(in))
	put("sites-enabled/status", statusSite)
	put("sites-enabled/replay", replaySite)
	put("sites-enabled/control", controlSite)
	if in.Methods.EAP() {
		put("mods-enabled/eap", eapMod(in))
		secret("certs/server.key", ensureNL(in.TLS.ServerKeyPEM))
		put("certs/server.pem", ensureNL(in.TLS.ServerChainPEM))
		put("certs/ca.pem", caFile(in.TLS.Authorities))
		put("sites-enabled/check-eap-tls", checkEAPTLSSite)
	}
	if in.Methods.PEAP || in.Methods.TTLS {
		put("sites-enabled/inner-tunnel", innerTunnelSite(in))
	}
	if in.Methods.PEAP {
		put("mods-enabled/mschap", mschapMod)
	}
	if in.FailMode == radrender.FailDefaults {
		put("mods-enabled/fallback", fallbackMod)
		put("fallback/quarantine", quarantineFile(in.Fallback))
		if hasZoneScope(in.Fallback) {
			put("mods-enabled/fallback-zones", zonesMod)
			put("fallback/zone-ports", zonePortsFile(in.Fallback))
		}
	}
	if in.RadSecPort != 0 && anyRadSec(in.Clients) {
		put("sites-enabled/tls", radsecSite(in))
	}
	return files, nil
}

func ensureNL(s string) string {
	if s != "" && !strings.HasSuffix(s, "\n") {
		return s + "\n"
	}
	return s
}

func anyRadSec(cs []radrender.Client) bool {
	for _, c := range cs {
		if c.RadSec {
			return true
		}
	}
	return false
}

// quote writes a FreeRADIUS double-quoted string.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// name makes a word usable as a section or policy name.
func name(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

func radiusdConf(in radrender.Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, `# Rendered by Testudo (radrender/v3). Do not edit: the next apply replaces it.
prefix = %s
exec_prefix = ${prefix}
sbindir = ${prefix}/sbin
libdir = ${prefix}/lib
localstatedir = %s
logdir = %s
raddbdir = %s
radacctdir = ${localstatedir}/detail
name = radiusd
confdir = ${raddbdir}
modconfdir = ${confdir}/mods-config
certdir = ${confdir}/certs
cadir = ${confdir}/certs
run_dir = %s
db_dir = ${localstatedir}
pidfile = ${run_dir}/${name}.pid

max_request_time = 30
cleanup_delay = 5
max_requests = 16384
hostname_lookups = no

log {
	destination = files
	colourise = no
	file = ${logdir}/radius.log
	stripped_names = no
	auth = no
	auth_badpass = no
	auth_goodpass = no
}

# BlastRADIUS (CVE-2024-3596): every request must carry a
# Message-Authenticator, and Proxy-State is never taken on trust.
security {
	allow_core_dumps = no
	max_attributes = 200
	reject_delay = 1
	status_server = yes
	require_message_authenticator = yes
	limit_proxy_state = yes
}

# Testudo never proxies.
proxy_requests = no

$INCLUDE clients.conf

thread pool {
	start_servers = 4
	max_servers = %d
	min_spare_servers = 2
	max_spare_servers = 8
	max_requests_per_server = 0
	auto_limit_acct = no
}

modules {
	$INCLUDE mods-enabled/
}

instantiate {
}

policy {
	$INCLUDE policy.d/
}

$INCLUDE sites-enabled/
`, in.Prefix, in.StateDir, in.LogDir, in.ConfDir, runDir, in.Threads)
	return b.String()
}

// dictionary holds Testudo's internal attributes (local range 3000-4000:
// never sent in a packet).
const dictionary = `# Rendered by Testudo: its internal attributes, never sent on the wire.
ATTRIBUTE	Testudo-MAC		3000	string
ATTRIBUTE	Testudo-Fallback	3001	string
ATTRIBUTE	Testudo-Fallback-Role	3002	string
ATTRIBUTE	Testudo-Inner-User	3003	string
ATTRIBUTE	Testudo-Decision	3004	string
ATTRIBUTE	Testudo-Reason		3005	string
ATTRIBUTE	Testudo-Client		3006	string
ATTRIBUTE	Testudo-Fallback-Zone	3007	string
`

func clientsConf(in radrender.Input) string {
	var b strings.Builder
	b.WriteString("# Rendered by Testudo from its RADIUS clients. Holds shared secrets.\n")
	clients := append([]radrender.Client(nil), in.Clients...)
	sort.Slice(clients, func(i, j int) bool { return clients[i].Name < clients[j].Name })
	for _, c := range clients {
		prefixes := append([]netip.Prefix(nil), c.Prefixes...)
		sort.Slice(prefixes, func(i, j int) bool { return prefixes[i].String() < prefixes[j].String() })
		for i, p := range prefixes {
			section := name(c.Name)
			if i > 0 {
				section += "_" + strconv.Itoa(i+1)
			}
			proto := "udp"
			if c.RadSec {
				proto = "*"
			}
			addrKey := "ipaddr"
			if p.Addr().Is6() {
				addrKey = "ipv6addr"
			}
			fmt.Fprintf(&b, `
client %s {
	%s = %s
	proto = %s
	secret = %s
	shortname = %s
	require_message_authenticator = yes
	limit_proxy_state = yes
	testudo_vendor = %s
	testudo_accounting_only = %s
}
`, section, addrKey, p.String(), proto, quote(c.Secret), quote(c.Name), quote(c.Vendor), yesNo(c.AccountingOnly))
		}
	}
	// Status-Server from Testudo's health check: a client list of its own,
	// used only by the loopback status listener.
	fmt.Fprintf(&b, `
clients testudo_status {
	client testudo_health {
		ipaddr = 127.0.0.1
		proto = udp
		secret = %s
		shortname = "testudo-health"
		require_message_authenticator = yes
	}
}
`, quote(healthSecret))
	return b.String()
}

// healthSecret is the loopback Status-Server secret. It protects nothing
// beyond the loopback listener, which only answers Status-Server.
const healthSecret = "testudo-status-loopback"

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

const modsAlways = `always reject {
	rcode = reject
}
always fail {
	rcode = fail
}
always ok {
	rcode = ok
}
always handled {
	rcode = handled
}
always noop {
	rcode = noop
}
always updated {
	rcode = updated
}
`

const attrFilterMod = `attr_filter attr_filter.access_reject {
	key = "%{User-Name}"
	filename = ${modconfdir}/attr_filter/access_reject
}
`

// A reject carries nothing but the EAP failure and its authenticator.
const attrFilterReject = `DEFAULT
	EAP-Message =* ANY,
	Message-Authenticator =* ANY
`

func restMod(in radrender.Input) string {
	section := func(name, path string) string {
		return fmt.Sprintf(`	%s {
		uri = "${..connect_uri}%s"
		method = 'post'
		body = 'json'
		timeout = 1.0
	}
`, name, path)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `# Testudo decides: every call goes to its decision API over a UNIX socket.
rest testudo {
	connect_uri = "http://testudo"
	connect_uri_socket = %s
	connect_timeout = 0.1
`, quote(in.Decision))
	b.WriteString(section("authenticate", "/v1/authenticate"))
	b.WriteString(section("post-auth", "/v1/post-auth"))
	b.WriteString(section("accounting", "/v1/accounting"))
	b.WriteString(restPool)
	b.WriteString("}\n\n")
	fmt.Fprintf(&b, `rest testudo_cert {
	connect_uri = "http://testudo"
	connect_uri_socket = %s
	connect_timeout = 0.1
`, quote(in.Decision))
	b.WriteString(section("authorize", "/v1/cert"))
	b.WriteString(restPool)
	b.WriteString("}\n")
	return b.String()
}

// No connection at start (FreeRADIUS must come up while Testudo is down:
// that is when the fail mode matters) and a short retry delay, so the pool
// reconnects within a second of Testudo's return instead of thirty.
const restPool = `	pool {
		start = 0
		min = 0
		max = ${thread[pool].max_servers}
		spare = 4
		uses = 0
		retry_delay = 1
		lifetime = 0
		idle_timeout = 60
	}
`

// Values are passed through urlquote so each line stays valid JSON.
const linelogMod = `linelog testudo_log {
	filename = ${logdir}/testudo.jsonl
	permissions = 0640
	escape_filenames = no
	format = ""
	reference = "messages.%{%{reply:Packet-Type}:-default}"
	messages {
		default = "{\"time\":\"%S\",\"event\":\"%{urlquote:%{reply:Packet-Type}}\",\"client\":\"%{urlquote:%{client:shortname}}\",\"user\":\"%{urlquote:%{User-Name}}\",\"mac\":\"%{urlquote:%{Calling-Station-Id}}\",\"port\":\"%{urlquote:%{NAS-Port-Id}}\",\"decision\":\"%{urlquote:%{control:Testudo-Decision}}\",\"fallback\":\"%{urlquote:%{control:Testudo-Fallback}}\",\"reason\":\"%{urlquote:%{control:Testudo-Reason}}\",\"module\":\"%{urlquote:%{Module-Failure-Message}}\"}"
	}
}
`

// Accounting Testudo could not take waits here and is replayed (R4).
const detailMod = `detail testudo_buffer {
	filename = ${radacctdir}/buffer.detail
	escape_filenames = no
	permissions = 0600
	header = "%t"
	locking = yes
}
`

const mschapMod = `# PEAP-MSCHAPv2 against Active Directory through Samba's ntlm_auth (Q2).
# The domain is the one the user typed (DOMAIN\user); without one, winbind
# takes the domain it is joined to.
mschap {
	use_mppe = yes
	require_encryption = yes
	require_strong = yes
	with_ntdomain_hack = yes
	ntlm_auth = "/usr/bin/ntlm_auth --request-nt-key --allow-mschapv2 --username=%{mschap:User-Name:-None} --domain=%{mschap:NT-Domain} --challenge=%{%{mschap:Challenge}:-00} --nt-response=%{%{mschap:NT-Response}:-00}"
	ntlm_auth_timeout = 10
}
`

func eapMod(in radrender.Input) string {
	def := "tls"
	if !in.Methods.EAPTLS {
		def = "peap"
		if !in.Methods.PEAP {
			def = "ttls"
		}
	}
	maxTLS := "1.2"
	if in.TLS.MinVersion == "1.3" {
		maxTLS = "1.3"
	}
	crl := "yes"
	for _, a := range in.TLS.Authorities {
		if a.CRLPEM == "" && !a.CRL {
			crl = "no" // revocation then comes from the decision API and OCSP
		}
	}
	// ca_file only with authorities to trust: FreeRADIUS refuses an empty
	// one, and TTLS and PEAP check no client certificate (EAP-TLS is off
	// without an authority, internal/nac/input.go).
	caLine := "\n\t\tca_file = ${cadir}/ca.pem"
	if len(in.TLS.Authorities) == 0 {
		crl, caLine = "no", ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `eap {
	default_eap_type = %s
	timer_expire = 60
	ignore_unknown_eap_types = no
	cisco_accounting_username_bug = no
	max_sessions = ${max_requests}

	tls-config tls-common {
		private_key_file = ${certdir}/server.key
		certificate_file = ${certdir}/server.pem%s
		auto_chain = no
		cipher_list = "DEFAULT"
		cipher_server_preference = yes
		tls_min_version = %s
		tls_max_version = %s
		ecdh_curve = ""
		check_crl = %s
		allow_expired_crl = no
		reject_unknown_intermediate_ca = yes
		cache {
			enable = no
		}
		verify {
		}
		ocsp {
			enable = %s
			override_cert_url = no
			use_nonce = yes
			timeout = 2
			softfail = no
		}
	}
`, def, caLine, quote(in.TLS.MinVersion), quote(maxTLS), crl, yesNo(in.TLS.OCSP))
	if in.Methods.EAPTLS {
		b.WriteString(`
	tls {
		tls = tls-common
		require_client_cert = yes
		virtual_server = check-eap-tls
	}
`)
	}
	if in.Methods.PEAP {
		b.WriteString(`
	peap {
		tls = tls-common
		default_eap_type = mschapv2
		copy_request_to_tunnel = yes
		use_tunneled_reply = no
		require_client_cert = no
		virtual_server = "inner-tunnel"
	}
`)
	}
	if in.Methods.TTLS {
		// The inner method is PAP (the decision API checks the password);
		// an inner EAP-MSCHAPv2 exists only with PEAP, whose MS-CHAP it
		// needs, so without PEAP the default names a method radiusd knows
		// by name and never runs.
		inner := "md5"
		if in.Methods.PEAP {
			inner = "mschapv2"
		}
		fmt.Fprintf(&b, `
	ttls {
		tls = tls-common
		default_eap_type = %s
		copy_request_to_tunnel = yes
		use_tunneled_reply = no
		require_client_cert = no
		virtual_server = "inner-tunnel"
	}
`, inner)
	}
	if in.Methods.PEAP {
		b.WriteString(`
	mschapv2 {
	}
`)
	}
	b.WriteString("}\n")
	return b.String()
}

func caFile(as []radrender.Authority) string {
	as = append([]radrender.Authority(nil), as...)
	sort.Slice(as, func(i, j int) bool { return as[i].Name < as[j].Name })
	var b strings.Builder
	b.WriteString("# Rendered by Testudo: trusted authorities for client certificates, with their CRLs.\n")
	for _, a := range as {
		fmt.Fprintf(&b, "# %s\n%s", a.Name, ensureNL(a.ChainPEM))
		if a.CRLPEM != "" {
			b.WriteString(ensureNL(a.CRLPEM))
		}
	}
	return b.String()
}

const fallbackMod = `# The fallback table (fail mode defaults): quarantined endpoints.
files testudo_quarantine {
	key = "%{Testudo-MAC}"
	# The fallback runs in post-auth, which reads postauth_usersfile.
	postauth_usersfile = ${confdir}/fallback/quarantine
}
`

// zonesMod finds the zone scope of the port a request came in on: the
// table is made from the switches' polls and reloaded with a HUP.
const zonesMod = `# The fallback table (fail mode defaults): switch ports in zone scopes.
files testudo_zones {
	key = "%{client:shortname}|%{NAS-Port-Id}"
	postauth_usersfile = ${confdir}/fallback/zone-ports
}
`

func hasZoneScope(f radrender.Fallback) bool {
	for _, s := range f.Scopes {
		if s.Zone {
			return true
		}
	}
	return false
}

func zonePortsFile(f radrender.Fallback) string {
	keys := make([]string, 0, len(f.ZonePorts))
	for k := range f.ZonePorts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# Rendered by Testudo: switch ports (client|port) in zone scopes, from the switches' last polls.\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s\n\tTestudo-Fallback-Zone := %s\n\n", quote(k), quote(f.ZonePorts[k]))
	}
	return b.String()
}

func quarantineFile(f radrender.Fallback) string {
	macs := append([]string(nil), f.Quarantined...)
	sort.Strings(macs)
	var b strings.Builder
	b.WriteString("# Rendered by Testudo: endpoints in quarantine, for when Testudo cannot be asked.\n")
	for _, m := range macs {
		fmt.Fprintf(&b, "%s\n\tTestudo-Fallback-Role := \"quarantine\"\n\n", quote(strings.ToLower(m)))
	}
	return b.String()
}

func listen(b *strings.Builder, typ string, addrs []string, port int) {
	for _, a := range addrs {
		switch {
		case a == "*":
			fmt.Fprintf(b, "listen {\n\ttype = %s\n\tipaddr = *\n\tport = %d\n}\n", typ, port)
			fmt.Fprintf(b, "listen {\n\ttype = %s\n\tipv6addr = ::\n\tport = %d\n}\n", typ, port)
		case strings.Contains(a, ":"):
			fmt.Fprintf(b, "listen {\n\ttype = %s\n\tipv6addr = %s\n\tport = %d\n}\n", typ, a, port)
		default:
			fmt.Fprintf(b, "listen {\n\ttype = %s\n\tipaddr = %s\n\tport = %d\n}\n", typ, a, port)
		}
	}
}

func defaultSite(in radrender.Input) string {
	var b strings.Builder
	b.WriteString("# Rendered by Testudo: every request is decided by Testudo's decision API.\nserver default {\n")
	listen(&b, "auth", in.Listen, in.AuthPort)
	listen(&b, "acct", in.Listen, in.AcctPort)
	for _, p := range in.ExtraAcctPorts {
		listen(&b, "acct", in.Listen, p)
	}
	b.WriteString(`
authorize {
	# Clients that only report accounting ask for nothing.
	if ("%{client:testudo_accounting_only}" == "yes") {
		update control {
			&Testudo-Reason := "accounting-only client"
		}
		reject
	}
	testudo_mac
	testudo_client
`)
	if in.Methods.EAP() {
		b.WriteString(`	if (&EAP-Message) {
		eap {
			ok = return
			updated = return
		}
	}
`)
	} else {
		b.WriteString(`	if (&EAP-Message) {
		update control {
			&Testudo-Reason := "no EAP method is enabled"
		}
		reject
	}
`)
	}
	if in.Methods.MAB {
		b.WriteString(`	# MAC authentication: the decision is taken in post-auth.
	if (!&EAP-Message && &Testudo-MAC) {
		update control {
			&Auth-Type := Accept
		}
		ok
	}
`)
	}
	b.WriteString(`}

authenticate {
`)
	if in.Methods.EAP() {
		b.WriteString("\tAuth-Type eap {\n\t\teap\n\t}\n")
	}
	b.WriteString(`}

preacct {
	testudo_mac
	testudo_client
}

accounting {
	testudo {
		fail = 1
		notfound = 1
		noop = 1
		reject = 1
		invalid = 1
		userlock = 1
	}
	if (!ok && !updated) {
		# Testudo cannot take it now: kept and replayed (server replay).
		testudo_buffer
	}
	ok
}

post-auth {
`)
	if in.Methods.PEAP || in.Methods.TTLS {
		b.WriteString(`	if (&session-state:Testudo-Inner-User) {
		update request {
			&Testudo-Inner-User := &session-state:Testudo-Inner-User
		}
	}
`)
	}
	b.WriteString(`	# In post-auth rlm_rest maps every 4xx to invalid (only authorize turns
	# 401 into reject): invalid is Testudo's refusal. fail (5xx, timeout, no
	# connection) ranks lowest, so the fallback's answer replaces it.
	testudo {
		reject = 2
		userlock = 2
		invalid = 2
		fail = 1
		notfound = 1
		noop = 1
		ok = 3
		updated = 3
	}
	if (reject || userlock || invalid) {
		update control {
			&Testudo-Decision := "reject"
		}
		reject
	}
	elsif (ok || updated) {
		update control {
			&Testudo-Decision := "accept"
		}
	}
	else {
		testudo_no_decision
	}
	testudo_log

	Post-Auth-Type REJECT {
		testudo_log
`)
	if in.Methods.EAP() {
		b.WriteString("\t\teap\n")
	}
	b.WriteString(`		attr_filter.access_reject
	}
}
}
`)
	return b.String()
}

const statusSite = `# Status-Server for Testudo's health check, loopback only.
server status {
	listen {
		type = status
		ipaddr = 127.0.0.1
		port = 18121
		clients = testudo_status
	}
	authorize {
		ok
		Autz-Type Status-Server {
			ok
		}
	}
}
`

// Accounting kept while Testudo could not take it, replayed until it does.
const replaySite = `server replay {
	listen {
		type = detail
		filename = ${radacctdir}/buffer.detail
		load_factor = 10
		poll_interval = 1
		retry_interval = 5
	}
	accounting {
		testudo {
			fail = 1
			notfound = 1
			noop = 1
			reject = 1
			invalid = 1
		}
		if (!ok && !updated) {
			fail
		}
	}
}
`

// radmin, read only, for Diagnostics.
const controlSite = `server control {
	listen {
		type = control
		socket = ${run_dir}/control.sock
		mode = ro
	}
}
`

const checkEAPTLSSite = `# Each client certificate is checked by Testudo during the handshake:
# revoked serials, bindings and authorities it no longer trusts.
server check-eap-tls {
authorize {
	testudo_client
	testudo_cert {
		reject = 1
		fail = 2
		notfound = 2
		noop = 2
		invalid = 2
		userlock = 1
		ok = 3
		updated = 3
	}
	if (reject || userlock) {
		update config {
			&Auth-Type := Reject
		}
	}
	elsif (ok || updated) {
		update config {
			&Auth-Type := Accept
		}
	}
	else {
		testudo_cert_no_decision
	}
}
}
`

func innerTunnelSite(in radrender.Input) string {
	var b strings.Builder
	b.WriteString(`# Inside PEAP and TTLS tunnels.
server inner-tunnel {
authorize {
`)
	if in.Methods.PEAP {
		b.WriteString("\tmschap\n")
	}
	b.WriteString(`	eap {
		ok = return
	}
`)
	if in.Methods.TTLS {
		b.WriteString(`	# TTLS with inner PAP: Testudo checks the password against the directory.
	if (&User-Password && !&control:Auth-Type) {
		update control {
			&Auth-Type := testudo_pap
		}
	}
`)
	}
	b.WriteString(`}

authenticate {
	Auth-Type eap {
		eap
	}
`)
	if in.Methods.PEAP {
		b.WriteString("\tAuth-Type MS-CHAP {\n\t\tmschap\n\t}\n")
	}
	if in.Methods.TTLS {
		b.WriteString("\tAuth-Type testudo_pap {\n\t\ttestudo\n\t}\n")
	}
	b.WriteString(`}

post-auth {
	update outer.session-state {
		&Testudo-Inner-User := &User-Name
	}
	Post-Auth-Type REJECT {
		ok
	}
}
}
`)
	return b.String()
}

func radsecSite(in radrender.Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, `# RADIUS over TLS (RFC 6614).
listen {
	type = auth+acct
	ipaddr = *
	port = %d
	proto = tcp
	virtual_server = default
	clients = radsec
	tls {
		private_key_file = ${certdir}/server.key
		certificate_file = ${certdir}/server.pem
		ca_file = ${cadir}/ca.pem
		require_client_cert = yes
		tls_min_version = "1.2"
		cipher_list = "DEFAULT"
	}
}
clients radsec {
`, in.RadSecPort)
	cs := append([]radrender.Client(nil), in.Clients...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].Name < cs[j].Name })
	for _, c := range cs {
		if !c.RadSec {
			continue
		}
		for i, p := range c.Prefixes {
			section := name(c.Name)
			if i > 0 {
				section += "_" + strconv.Itoa(i+1)
			}
			fmt.Fprintf(&b, "\tclient %s {\n\t\tipaddr = %s\n\t\tproto = tls\n\t\tsecret = radsec\n\t\tshortname = %s\n\t\ttestudo_vendor = %s\n\t\ttestudo_accounting_only = %s\n\t}\n",
				section, p.String(), quote(c.Name), quote(c.Vendor), yesNo(c.AccountingOnly))
		}
	}
	b.WriteString("}\n")
	return b.String()
}
