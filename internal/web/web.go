// Package web implements the optional HTTP UI. It mirrors the TUI views
// (Dashboard, Flows, Devices, Interfaces, Routes, Firewall, NAT, Alerts,
// Settings) as a single-page app served from embedded assets. Auth is
// session-cookie based; credentials live in the auth package.
package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dateo/testudo/internal/anomaly"
	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/invsnap"
	"github.com/dateo/testudo/internal/overview"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/samlauth"
)

//go:generate go run ./designtokens/cmd

//go:embed assets
var assetsFS embed.FS

// Server is the HTTP UI. Build one per process and call ListenAndServe.
type Server struct {
	// inv keeps the hourly inventory snapshots (changes.go).
	inv *invsnap.Store
	// ovDefs are the overview definitions (overviews.go), loaded once.
	ovOnce sync.Once
	ovDefs map[string]overview.Def
	ovErr  error
	Engine *engine.Engine
	Addr   string
	// TLS selects HTTPS (operator cert or auto self-signed). Zero = plain HTTP.
	TLS TLSConfig
	// Issuer is the label authenticator apps show for TOTP enrollments.
	Issuer string

	loginTmpl    *template.Template
	mux          *http.ServeMux
	static       *staticSet
	index        *staticAsset  // index.html with versioned asset URLs
	gallery      *staticAsset  // gallery.html (the component gallery)
	wallPage     *staticAsset  // wall.html (wall mode, ADR O6)
	sessionPage  *staticAsset  // session.html (remote sessions, ADR 0046)
	wallPairs    wallPairs     // codes screens show until they are paired
	mobileReplay mobileReplays // device signatures taken (ADR 0042)
	// testPAM stands in for the engine's access manager in tests, which
	// cannot start the real one (it needs netops).
	testPAM *pam.Manager
	// testSessions stands in for the engine's console sessions in tests.
	testSessions remoteSessions
	// testAnomalies stands in for the engine's anomaly detector in tests.
	testAnomalies *anomaly.Detector
	// push sends notices to registered phones (pushsend.go).
	push pushState
	// alerts are the recent WARN+ alerts for notices (alertnotices.go).
	alerts alertLog
	// vpnMu keeps two phones registering at once from taking the same
	// address (ADR 0042, M3).
	vpnMu sync.Mutex

	mu sync.RWMutex
	// sessions caches the sessions this member has seen; shared holds them
	// for every member.
	sessions map[string]*sessionRecord
	shared   *shared
	// clusterSelf, clusterState and clusterFormer, when set, answer
	// signInSelf, modelState and former instead of the engine (tests that
	// stand in for members).
	clusterSelf   func() (member string, leads bool)
	clusterState  func() *confstore.State
	clusterFormer func() bool

	// PublicURL is the address people reach this console at, for sending
	// visitors of published services here to log in. Empty uses the
	// address the identity provider redirects to.
	PublicURL string
	// TopologyFixtures lets GET /api/v1/topology answer ?fixture= from the
	// scenarios built into the binary (--topology-fixtures).
	TopologyFixtures bool
	fixtures         topoFixtures
	// TestHooks registers the routes the browser tests drive the console
	// with (--test-hooks, refused in release builds): POST
	// /api/test/live-push pushes live data as if the engine had sent it.
	TestHooks bool
	// ControlSocket is the path of the control socket for the command line;
	// "" serves none.
	ControlSocket string

	// logins counts failed logins per address.
	logins loginLimiter
	// steps holds sign-ins between their password and their code.
	steps loginSteps

	// oidc is the identity-provider integration; OIDCHTTPClient replaces
	// the HTTP client used towards the provider (tests, private CAs).
	oidc           oidcState
	saml           samlState
	portals        portalState
	OIDCHTTPClient *http.Client

	// stopping is closed when the server shuts down; long-lived responses
	// (the configuration event stream, the live views) end on it.
	stopping <-chan struct{}

	// live pushes the console's snapshot to every open console.
	live *liveHub
}

// sessionRecord is one logged-in browser. The role is captured at login so a
// demotion takes effect on the next login, not mid-session (the admin can
// disable the account to cut a live session).
type sessionRecord struct {
	// key names the session in the store (signins.Key of its token);
	// member is the member whose session it is, "" for a cluster session
	// the leader recorded (ADR 0055).
	key       string
	member    string
	user      string
	role      auth.Role
	expiresAt time.Time
	// principal is what the caller may do. For logins the model decides
	// about, login and index let it be worked out again when the model
	// changes; oidc holds the provider's tokens of such a session.
	principal identity.Principal
	login     *identity.Login
	index     int64
	oidc      *oidcSession
	saml      *samlSession
	// enroll: the session may only set up the second factor its sign-in
	// requires (mfa.go); pendingTOTP is the secret made for it until a
	// code confirms it, on this member only.
	enroll      bool
	pendingTOTP string
	// device is the paired phone a device token's session belongs to
	// (ADR 0042); "" for a console session.
	device string
}

const (
	sessionCookieName = "testudo_sid"
	sessionTTL        = 8 * time.Hour
)

// ctxKey keys the session record in the request context.
type ctxKey int

const sessionCtxKey ctxKey = 1

// actorFrom returns the logged-in user name for audit rows ("" when unknown).
func actorFrom(r *http.Request) string {
	if rec, ok := r.Context().Value(sessionCtxKey).(*sessionRecord); ok && rec != nil {
		return rec.user
	}
	return ""
}

// roleFrom returns the logged-in user's role (viewer when unknown).
func roleFrom(r *http.Request) auth.Role {
	if rec, ok := r.Context().Value(sessionCtxKey).(*sessionRecord); ok && rec != nil {
		return rec.role
	}
	return auth.RoleViewer
}

// netops returns the engine's netops writer stamped with the request's actor
// so every kernel mutation this request triggers carries the human in its
// audit row. nil when netops is unavailable (callers check as before).
func (s *Server) netops(r *http.Request) *netops.Writer {
	return s.Engine.Netops().WithActor(actorFrom(r))
}

// New constructs an unstarted Server. Mux is built lazily on first ListenAndServe.
func New(eng *engine.Engine, addr string) *Server {
	srv := &Server{
		Engine: eng, Addr: addr, Issuer: "Testudo",
		sessions: make(map[string]*sessionRecord),
		shared:   &shared{},
	}
	srv.live = newLiveHub(srv)
	if eng != nil {
		if sec, ok := eng.SessionStore(); ok {
			srv.shared.sec, srv.shared.local = sec, sec.Local()
		}
	}
	return srv
}

func (s *Server) buildMux() error {
	mux := http.NewServeMux()

	staticFS, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		return fmt.Errorf("sub assets: %w", err)
	}
	s.static, err = newStaticSet(staticFS)
	if err != nil {
		return fmt.Errorf("prepare assets: %w", err)
	}
	mux.Handle("/static/", http.StripPrefix("/static", s.static))

	// The two pages reference assets by content hash (see staticSet).
	indexBytes, err := assetsFS.ReadFile("assets/index.html")
	if err != nil {
		return fmt.Errorf("read index.html: %w", err)
	}
	s.index = &staticAsset{body: s.static.Version(indexBytes), ctype: "text/html; charset=utf-8"}
	galleryBytes, err := assetsFS.ReadFile("assets/gallery.html")
	if err != nil {
		return fmt.Errorf("read gallery.html: %w", err)
	}
	s.gallery = &staticAsset{body: s.static.Version(galleryBytes), ctype: "text/html; charset=utf-8"}
	wallBytes, err := assetsFS.ReadFile("assets/wall.html")
	if err != nil {
		return fmt.Errorf("read wall.html: %w", err)
	}
	s.wallPage = &staticAsset{body: s.static.Version(wallBytes), ctype: "text/html; charset=utf-8"}
	sessionBytes, err := assetsFS.ReadFile("assets/session.html")
	if err != nil {
		return fmt.Errorf("read session.html: %w", err)
	}
	s.sessionPage = &staticAsset{body: s.static.Version(sessionBytes), ctype: "text/html; charset=utf-8"}
	sum := sha256.Sum256(s.index.body)
	s.index.hash = hex.EncodeToString(sum[:])[:12]
	if s.index.gz, err = gzipBytes(s.index.body); err != nil {
		return fmt.Errorf("gzip index.html: %w", err)
	}

	loginBytes, err := assetsFS.ReadFile("assets/login.html")
	if err != nil {
		return fmt.Errorf("read login.html: %w", err)
	}
	t, err := template.New("login").Parse(string(s.static.Version(loginBytes)))
	if err != nil {
		return fmt.Errorf("parse login.html: %w", err)
	}
	s.loginTmpl = t

	mux.HandleFunc("/login", s.signInAtLeader(s.handleLogin))
	mux.HandleFunc("/healthz", s.handleHealthz)
	// EST enrolment (RFC 7030) for network access: the authority's
	// certificates for anyone, a signed certificate for a one-time code.
	mux.HandleFunc("GET /.well-known/est/cacerts", func(w http.ResponseWriter, r *http.Request) {
		p7, err := s.Engine.NACCACerts()
		if err != nil {
			http.Error(w, "no authority", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/pkcs7-mime")
		w.Header().Set("Content-Transfer-Encoding", "base64")
		w.Write([]byte(base64.StdEncoding.EncodeToString(p7)))
	})
	mux.HandleFunc("POST /.well-known/est/simpleenroll", func(w http.ResponseWriter, r *http.Request) {
		_, code, ok := r.BasicAuth()
		if !ok || code == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="testudo-est"`)
			http.Error(w, "the enrolment code is the password", http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(raw)), ""))
		if err != nil {
			http.Error(w, "a base64 PKCS#10 request", http.StatusBadRequest)
			return
		}
		p7, err := s.Engine.NACEnrol(r.Context(), code, der)
		switch {
		case errors.Is(err, engine.ErrEnrolCode):
			w.Header().Set("WWW-Authenticate", `Basic realm="testudo-est"`)
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		case err != nil:
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/pkcs7-mime; smime-type=certs-only")
		w.Header().Set("Content-Transfer-Encoding", "base64")
		w.Write([]byte(base64.StdEncoding.EncodeToString(p7)))
	})
	// SCEP (RFC 8894) for network access: devices and MDMs enrol with the
	// one-time code as the challenge password.
	mux.HandleFunc("/scep", s.handleSCEP)
	mux.HandleFunc("/cgi-bin/pkiclient.exe", s.handleSCEP)
	// The CRLs of Testudo's own authorities, for anyone to check against
	// (network access, R11): only those a certificate authority object uses.
	mux.HandleFunc("GET /pki/{file}", func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutSuffix(r.PathValue("file"), ".crl")
		crl, found := s.Engine.NACPublicCRL(name)
		if !ok || !found {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/pkix-crl")
		w.Write(crl)
	})
	mux.HandleFunc("/readyz", s.handleReadyz)
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/api/logout", s.handleLogout)
	mux.HandleFunc("/api/setup", s.handleSetup)
	mux.HandleFunc("/access/login", s.handleAccessLogin)
	s.Engine.SetForwardAuth(http.HandlerFunc(s.handleForwardAuth))
	s.Engine.SetNACPassword(s.networkPassword)
	mux.HandleFunc("/auth/oidc/login", s.signInAtLeader(s.handleOIDCLogin))
	mux.HandleFunc("/auth/oidc/callback", s.signInAtLeader(s.handleOIDCCallback))
	mux.HandleFunc("/auth/oidc/backchannel-logout", s.handleOIDCBackchannelLogout)
	mux.HandleFunc(samlauth.LoginPath, s.signInAtLeader(s.handleSAMLLogin))
	mux.HandleFunc(samlauth.ACSPath, s.signInAtLeader(s.handleSAMLACS))
	mux.HandleFunc(samlauth.MetadataPath, s.handleSAMLMetadata)
	mux.HandleFunc(samlauth.SLOPath, s.handleSAMLSLO)
	mux.HandleFunc("/api/me", s.protect(s.handleMe))
	mux.HandleFunc("/api/me/passwd", s.protect(s.handleMePasswd))
	mux.HandleFunc("/api/me/totp/enroll", s.protect(s.handleMeTOTPEnroll))
	mux.HandleFunc("/api/me/totp/disable", s.protect(s.handleMeTOTPDisable))
	mux.HandleFunc("/api/me/totp/confirm", s.protect(s.handleMeTOTPConfirm))

	// User management (admin only - see adminOnly).

	// Privileged access: JIT grants compiled into firewall rules for the
	// requester's WireGuard peers. See internal/pam and docs/architecture/privileged-access.md.
	mux.HandleFunc("/api/pam", s.protect(s.handlePAM))
	mux.HandleFunc("GET /api/wifi/roaming", s.protect(s.handleWiFiRoaming))
	mux.HandleFunc("/api/pam/request", s.protect(s.handlePAMRequest))
	mux.HandleFunc("/api/pam/approve", s.protect(s.handlePAMApprove))
	mux.HandleFunc("/api/pam/deny", s.protect(s.handlePAMDeny))
	mux.HandleFunc("/api/pam/revoke", s.protect(s.handlePAMRevoke))
	mux.HandleFunc("/api/pam/breakglass", s.protect(s.handlePAMBreakGlass))
	mux.HandleFunc("/api/pam/ssh/cert", s.protect(s.handlePAMSSHCert))
	mux.HandleFunc("/api/pam/ssh/host-cert", s.protect(s.handlePAMSSHHostCert))
	// Console sessions through the managed remote gateway (ADR 0046).
	mux.HandleFunc("GET /console/session", s.protect(s.handleSessionPage))
	mux.HandleFunc("GET /api/pam/sessions/{grant}/tunnel", s.protect(s.handleRemoteTunnel))
	mux.HandleFunc("GET /api/pam/sessions/{grant}/recordings", s.protect(s.handleRemoteRecordings))

	mux.HandleFunc("/api/snapshot", s.protect(s.handleSnapshot))
	mux.HandleFunc("/api/live", s.protect(s.handleLive))
	if s.TestHooks {
		mux.HandleFunc("POST /api/test/live-push", s.protect(s.handleTestLivePush))
		mux.HandleFunc("POST /api/test/observe", s.protect(s.handleTestObserve))
		mux.HandleFunc("GET /api/test/portal-preview", s.protect(s.handleTestPortalPreview))
	}
	mux.HandleFunc("/api/settings", s.protect(s.handleSettings))
	mux.HandleFunc("/api/baseline/reset", s.protect(s.handleBaselineReset))
	mux.HandleFunc("/api/probe", s.protect(s.handleProbe))
	mux.HandleFunc("/api/series", s.protect(s.handleSeries))
	mux.HandleFunc("GET /api/v1/metrics", s.protect(s.handleMetricSeries))
	mux.HandleFunc("GET /api/v1/overviews", s.protect(s.handleOverviewList))
	mux.HandleFunc("GET /api/v1/overviews/{area}", s.protectWall(s.handleOverview))
	mux.HandleFunc("GET /console/wall", s.handleWall)
	mux.HandleFunc("GET /console/wall/state", s.handleWallState)
	mux.HandleFunc("GET /console/wall/pair", s.handleWallPair)
	mux.HandleFunc("POST /api/v1/wall-displays/pair", s.protect(s.handleWallPairAPI))
	// System › Updates: this member's own (ADR 0047).
	mux.HandleFunc("GET /api/v1/system/updates", s.protect(s.handleUpdates))
	mux.HandleFunc("POST /api/v1/system/updates/check", s.protect(s.handleUpdateCheck))
	mux.HandleFunc("POST /api/v1/system/updates/install", s.protect(s.handleUpdateInstall))
	mux.HandleFunc("POST /api/v1/system/updates/reboot", s.protect(s.handleUpdateReboot))
	mux.HandleFunc("POST /api/v1/system/updates/rollback", s.protect(s.handleUpdateRollback))
	// The Testudo app (ADR 0042): pairing, device tokens, the caller and
	// their privileged access.
	mux.HandleFunc("POST /api/v1/me/devices/pair", s.protect(s.handleMobilePairStart))
	mux.HandleFunc("GET /api/v1/me/devices", s.protect(s.handleMyDevices))
	mux.HandleFunc("DELETE /api/v1/me/devices/{id}", s.protect(s.handleMyDeviceDelete))
	mux.HandleFunc("GET /api/v1/me", s.protect(s.handleMeV1))
	// The app signing in (no QR code): the console's sign-in, then a code.
	mux.HandleFunc("GET /api/v1/mobile/signin", s.handleMobileSignIn)
	mux.HandleFunc("POST /api/v1/mobile/pair", s.signInAtLeader(s.handleMobilePair))
	mux.HandleFunc("POST /api/v1/mobile/token", s.signInAtLeader(s.handleMobileToken))
	mux.HandleFunc("GET /api/v1/me/access/requestable", s.protect(s.handleAccessRequestable))
	mux.HandleFunc("GET /api/v1/me/access/grants", s.protect(s.handleAccessMyGrants))
	mux.HandleFunc("GET /api/v1/me/access/standing", s.protect(s.handleMyStandingAccess))
	mux.HandleFunc("POST /api/v1/me/access/requests", s.protect(s.handleAccessRequestV1))
	mux.HandleFunc("POST /api/v1/me/access/grants/{id}/revoke", s.protect(s.handleAccessRevokeV1))
	mux.HandleFunc("GET /api/v1/me/access/approvals", s.protect(s.handleAccessApprovals))
	mux.HandleFunc("POST /api/v1/me/access/grants/{id}/decision", s.protect(s.handleAccessDecide))
	mux.HandleFunc("PUT /api/v1/me/devices/current/push", s.protect(s.handleMyPushPut))
	mux.HandleFunc("DELETE /api/v1/me/devices/current/push", s.protect(s.handleMyPushDelete))
	mux.HandleFunc("PUT /api/v1/me/devices/current/activity", s.protect(s.handleMyActivityPut))
	mux.HandleFunc("DELETE /api/v1/me/devices/current/activity", s.protect(s.handleMyActivityDelete))
	mux.HandleFunc("GET /api/v1/me/devices/current/vpn", s.protect(s.handleMyVPNGet))
	mux.HandleFunc("PUT /api/v1/me/devices/current/vpn", s.protect(s.handleMyVPNPut))
	mux.HandleFunc("DELETE /api/v1/me/devices/current/vpn", s.protect(s.handleMyVPNDelete))
	mux.HandleFunc("POST /api/v1/me/devices/current/posture", s.protect(s.handleMyPosturePost))
	mux.HandleFunc("GET /api/v1/me/notices", s.protect(s.handleMyNotices))
	mux.HandleFunc("GET /api/v1/me/status", s.protect(s.handleMyStatus))
	mux.HandleFunc("GET /api/v1/me/stream", s.protect(s.handleMyStream))
	mux.HandleFunc("GET /api/v1/summary", s.protect(s.handleSummary))
	mux.HandleFunc("POST /api/v1/summary/send", s.protect(s.handleSummary))
	mux.HandleFunc("GET /api/v1/anomalies", s.protect(s.handleAnomalies))
	mux.HandleFunc("GET /api/v1/changes/since", s.protect(s.handleChangesSince))
	mux.HandleFunc("POST /api/v1/changes/seen", s.protect(s.handleChangesSeen))
	mux.HandleFunc("GET /api/v1/anomalies/{id}", s.protect(s.handleAnomaly))
	mux.HandleFunc("POST /api/v1/anomalies/{id}/{action}", s.protect(s.handleAnomalyDecide))
	mux.HandleFunc("/api/sessions", s.protect(s.handleSessions))
	mux.HandleFunc("/api/session/detail", s.protect(s.handleSessionDetail))
	mux.HandleFunc("/api/session/snapshot", s.protect(s.handleSnapshotPayload))

	// Capture
	mux.HandleFunc("/api/capture/start", s.protect(s.handleCaptureStart))
	mux.HandleFunc("/api/capture/stop", s.protect(s.handleCaptureStop))
	mux.HandleFunc("/api/capture/clear", s.protect(s.handleCaptureClear))

	// Interfaces

	// Routes

	// Firewall / NAT: rules are model objects; these show the running state.
	mux.HandleFunc("/api/firewall/reset-counter", s.protect(s.handleFirewallResetCounter))
	mux.HandleFunc("/api/firewall/view", s.protect(s.handleFirewallView))
	mux.HandleFunc("/api/firewall/rendered", s.protect(s.handleFirewallRendered))
	mux.HandleFunc("/api/conntrack/flush", s.protect(s.handleConntrackFlush))

	// TCPDump
	mux.HandleFunc("/api/tcpdump/start", s.protect(s.handleTCPDumpStart))
	mux.HandleFunc("/api/tcpdump/stop", s.protect(s.handleTCPDumpStop))
	mux.HandleFunc("/api/tcpdump/remove", s.protect(s.handleTCPDumpRemove))
	mux.HandleFunc("GET /api/tcpdump/download", s.protect(s.handleTCPDumpDownload))

	// Device connect launchpad
	mux.HandleFunc("/api/device/scan", s.protect(s.handleDeviceScan))
	mux.HandleFunc("GET /api/devices/{id}", s.protect(s.handleDevice))
	mux.HandleFunc("GET /api/devices/suggestions", s.protect(s.handleDeviceSuggestions))
	mux.HandleFunc("GET /api/flows/external", s.protect(s.handleExternalFlows))
	mux.HandleFunc("/api/device/nmap-scan", s.protect(s.handleDeviceNmapScan))
	mux.HandleFunc("/api/connect", s.protect(s.handleConnect))

	if err := s.mountConfig(mux); err != nil {
		return err
	}

	mux.HandleFunc("/console/_gallery", s.protect(s.handleGallery))
	mux.HandleFunc("/", s.protect(s.handleRoot))

	s.mux = mux
	return nil
}

// ListenAndServe blocks until ctx is cancelled or the server errors. With TLS
// configured it serves HTTPS (TLS 1.2+); a self-signed certificate is
// generated on first use when TLS.Auto is set and its fingerprint logged so
// the operator can pin it.
func (s *Server) ListenAndServe(ctx context.Context) error {
	s.stopping = ctx.Done()
	if err := s.buildMux(); err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              s.Addr,
		Handler:           s.withTransport(s.mux),
		ReadHeaderTimeout: 5 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
	cert, key, err := s.TLS.resolve()
	if err != nil {
		return fmt.Errorf("tls: %w", err)
	}
	// Stores the handlers read are open before the first request.
	s.openInventory()
	errCh := make(chan error, 1)
	if cert != "" {
		if fp := certFingerprint(cert); fp != "" {
			log.Printf("web: serving HTTPS on %s, certificate SHA-256 %s", s.Addr, fp)
		}
		go func() { errCh <- srv.ListenAndServeTLS(cert, key) }()
	} else {
		go func() { errCh <- srv.ListenAndServe() }()
	}

	go s.gcSessionsLoop(ctx)
	go s.recordSeries(ctx)
	go s.inventoryLoop(ctx)
	go s.summaryLoop(ctx)
	kick := make(chan struct{}, 1)
	go s.alertLoop(ctx, func() {
		select {
		case kick <- struct{}{}:
		default:
		}
	})
	go s.pushLoop(ctx, kick)
	s.startPortals(ctx)
	if s.ControlSocket != "" {
		go s.serveControl(ctx, s.ControlSocket)
	}

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// ---- auth helpers ----

// protect authenticates the session, rejects cross-origin mutations, checks
// what the route needs (the route table, routeneeds.go), and attaches the
// session to the request context so handlers can name the actor in audit
// rows.
func (s *Server) protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fail := http.Error
		if appRequest(r) {
			fail = func(w http.ResponseWriter, msg string, status int) { writeProblem(w, status, msg) }
		}
		rec := s.session(r)
		if rec == nil {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				fail(w, "unauthorized: no session, or the device token ran out or its device was disabled or unpaired", http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && !sameOrigin(r) {
			fail(w, "cross-origin request rejected", http.StatusForbidden)
			return
		}
		if rec.enroll && !setupPaths[r.URL.Path] {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.Error(w, msgSetupFirst, http.StatusForbidden)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		// Credentials and access decisions are the leader's (ADR 0055).
		if s.atLeader(w, r, rec) {
			return
		}
		// What the route needs (routeneeds.go), decided by internal/authz;
		// a decision on a change or an operational action is audited.
		ok, why := s.decideRoute(r, rec)
		// Root on the control socket is an administrator; every call it
		// makes is audited, reads too (ADR Z1).
		if rec.user == ControlActor && s.Engine != nil {
			s.Engine.Audit(ControlActor, "control_socket", fmt.Sprintf(`{"method":%q,"path":%q}`, r.Method, r.URL.Path), nil)
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if need := routeNeeds[r.Pattern]; !need.session {
				d := authz.Decision{Allow: ok, Reason: why}
				if ok {
					d.Permission = "route " + r.Pattern
				}
				s.auditDecision(rec.user, authz.Request{Action: need.action, Resource: strings.Join(need.areas, "|")}, d)
			}
		}
		if !ok {
			fail(w, "forbidden: "+why, http.StatusForbidden)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec)))
	}
}

// appRequest is a request of the Testudo app to one of its routes: it
// gets its errors as Problem JSON (openapi.json). The console's pages that
// share a route (overviews, alerts) keep their plain-text answers.
func appRequest(r *http.Request) bool {
	if !deviceRoutes[r.Pattern] {
		return false
	}
	h := r.Header.Get("Authorization")
	return strings.HasPrefix(r.URL.Path, "/api/v1/me") || (len(h) > 7 && strings.EqualFold(h[:7], "bearer "))
}

func hasPrefixAny(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// sameOrigin is the CSRF guard for state-changing requests: browsers always
// send Origin (and Sec-Fetch-Site) on cross-site POSTs, so a mismatch means a
// foreign page is driving the session. Requests without either header (curl,
// scripts holding a session cookie) pass - the cookie is SameSite=Lax too.
func sameOrigin(r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" && origin != "null" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" && sfs != "same-origin" && sfs != "none" {
		return false
	}
	return true
}

// session returns the live session for the request, or nil.
func (s *Server) session(r *http.Request) *sessionRecord {
	// A request a member passed on to this leader: the leader found the
	// session itself (leader.go).
	if rec, ok := r.Context().Value(forwardedRecKey).(*sessionRecord); ok {
		return rec
	}
	if rec := controlSession(r); rec != nil {
		return rec
	}
	if rec := s.tokenSession(r); rec != nil {
		return rec
	}
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}
	rec := s.loadSession(c.Value)
	// A device token's session is good as a bearer token only.
	if rec == nil || time.Now().After(rec.expiresAt) || rec.device != "" {
		return nil
	}
	if !s.current(rec) || !s.oidcFresh(r.Context(), rec, c.Value) {
		return nil
	}
	return rec
}

func (s *Server) authed(r *http.Request) bool { return s.session(r) != nil }

// loginView is the login template's data.
type loginView struct {
	Error    string
	Username string
	// NeedCode asks for a one-time code beside the password (the host's
	// PAM stack asks for both at once); Step is "code" on the second step
	// of a local sign-in, which asks for the code alone.
	NeedCode bool
	Step     string
	// MinPassword is the shortest password the setup step takes.
	MinPassword int
	// Provider is the name of the identity provider when one is enabled;
	// SAML that of the SAML identity provider.
	Provider string
	SAML     string
	// Expired says the console sent the admin here because the session
	// ended.
	Expired bool
	// The brand pane: who this node is, and the sign-in notice.
	Node        engine.LoginIdentity
	NoticeTitle string
	NoticeText  []string
}

// loginView fills in what every rendering of the login page shows.
func (s *Server) loginView(v loginView) loginView {
	v.MinPassword = localauth.MinPassword
	if p := s.oidcProvider(); p != nil {
		v.Provider = p.Name
	}
	if p := s.samlProvider(); p != nil {
		v.SAML = p.Name
	}
	if s.Engine != nil {
		v.Node = s.Engine.LoginIdentity()
		if lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(v.Node.Notice, "\r", "")), "\n"); len(lines) > 0 && lines[0] != "" {
			v.NoticeTitle = lines[0]
			if len(lines) > 4 {
				lines = lines[:4]
			}
			v.NoticeText = lines[1:]
		}
	}
	return v
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		v := loginView{Expired: r.URL.Query().Get("reason") == "expired"}
		// A node waiting for its first administrator asks for the setup
		// code (the appliance); a host account may still sign in.
		if s.Engine != nil && s.Engine.SetupPending() && r.URL.Query().Get("signin") == "" {
			v.Step = "setup"
		}
		_ = s.loginTmpl.Execute(w, s.loginView(v))
		return
	case http.MethodPost:
		// A foreign page must not sign the browser in, to an account of
		// its choosing (login CSRF). The first-start setup posts here too.
		if !sameOrigin(r) {
			http.Error(w, "cross-origin sign-in rejected", http.StatusForbidden)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		from := clientIP(r)
		if r.FormValue("step") == "code" {
			s.loginCode(w, r, from)
			return
		}
		if r.FormValue("step") == "setup" {
			s.loginSetup(w, r, from)
			return
		}
		user := strings.TrimSpace(r.FormValue("username"))
		pass := r.FormValue("password")
		code := r.FormValue("code")
		if !s.loginAllowed(from) {
			s.Engine.Audit(user, "login", fmt.Sprintf(`{"result":"throttled","from":%q}`, from), errors.New("too many failed logins"))
			w.WriteHeader(http.StatusTooManyRequests)
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msgThrottled, Username: user}))
			return
		}
		// A local user of the model logs in with the password Testudo
		// keeps; every other name is asked of the directories, then of the
		// host's PAM stack (its break-glass accounts among them).
		st := s.modelState()
		if localauth.Find(st, user) == nil {
			if s.directoryLogin(w, r, st, user, pass) {
				return
			}
			// A host account is the member's that it was typed on.
			if s.passBack(w, r) {
				return
			}
			if netops.PAMAvailable() {
				s.pamLogin(w, r, user, pass, code)
				return
			}
		}
		sec := s.Engine.LocalSecrets()
		u, err := localauth.Authenticate(st, sec, user, pass, code, time.Now())
		if errors.Is(err, localauth.ErrTOTPRequired) {
			// The password was right: the second step asks for the code.
			setLoginStepCookie(w, r, s.steps.start(user, from, time.Now()))
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "code", Username: user}))
			return
		}
		s.finishLocalLogin(w, r, u, user, from, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// loginCode is the second step of a local sign-in: the code alone, for
// the user whose password the first step checked.
func (s *Server) loginCode(w http.ResponseWriter, r *http.Request, from string) {
	c, err := r.Cookie(loginStepCookie)
	var user string
	ok := err == nil
	if ok {
		user, ok = s.steps.user(c.Value, from, time.Now())
	}
	if !ok {
		setLoginStepCookie(w, r, "")
		w.WriteHeader(http.StatusUnauthorized)
		_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msgStepExpired}))
		return
	}
	if rec, next := s.steps.pending(c.Value); rec != nil {
		s.pendingCode(w, r, c.Value, from, rec, next)
		return
	}
	st, sec := s.modelState(), s.Engine.LocalSecrets()
	u := localauth.Find(st, user)
	if u == nil || !localauth.VerifyCode(sec, u.ID, r.FormValue("code"), time.Now()) {
		s.loginFailed(from)
		s.Engine.Audit(user, "login", fmt.Sprintf(`{"source":"local","result":"denied","step":"code","from":%q}`, from), localauth.ErrInvalid)
		if !s.steps.failed(c.Value) || !s.loginAllowed(from) {
			setLoginStepCookie(w, r, "")
			w.WriteHeader(http.StatusUnauthorized)
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msgThrottled, Username: user}))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "code", Username: user, Error: msgCodeWrong}))
		return
	}
	s.steps.end(c.Value)
	setLoginStepCookie(w, r, "")
	var lerr error
	if u.Disabled {
		lerr = localauth.ErrDisabled
	}
	s.finishLocalLogin(w, r, u, user, from, lerr)
}

// finishLocalLogin ends a local sign-in: a session, or the page with what
// went wrong.
func (s *Server) finishLocalLogin(w http.ResponseWriter, r *http.Request, u *model.User, user, from string, err error) {
	st := s.modelState()
	var p identity.Principal
	login := identity.Login{Source: identity.SourceLocal, Username: user}
	if err == nil {
		p, err = identity.Resolve(st, login)
		if err == nil && !consoleAccess(p) {
			err = errNoConsole
		}
	}
	if err != nil {
		s.loginFailed(from)
		s.Engine.Audit(user, "login", fmt.Sprintf(`{"source":"local","result":"denied","from":%q}`, from), err)
		status, view := http.StatusUnauthorized, loginView{Error: s.invalidWithAttempts(from), Username: user}
		switch {
		case errors.Is(err, localauth.ErrDisabled), errors.Is(err, identity.ErrDisabled):
			view.Error = msgDisabled
		case errors.Is(err, identity.ErrNoRole), errors.Is(err, errNoConsole):
			status, view.Error = http.StatusForbidden, refusalMessage(err)
		}
		w.WriteHeader(status)
		_ = s.loginTmpl.Execute(w, s.loginView(view))
		return
	}
	// The code was checked with the password when the user has one.
	mfa := s.hasFactor(&login)
	rec := &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login}
	if !s.secondFactor(w, r, rec, "", mfa) {
		return
	}
	s.Engine.Audit(u.Username, "login", fmt.Sprintf(`{"source":"local","role":%q,"mfa":%v,"mfa_setup":%v,"from":%q}`, p.LegacyRole(), mfa, rec.enroll, from), nil)
	http.Redirect(w, r, s.afterLogin(w, r), http.StatusSeeOther)
}

// handleMe tells the page who is logged in and what they may do.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	rec := r.Context().Value(sessionCtxKey).(*sessionRecord)
	s.mu.RLock()
	setup := rec.enroll
	s.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		// A second factor the sign-in requires, and whether the session
		// has to set it up before anything else.
		"mfa_required": rec.principal.NeedsMFA,
		"mfa_setup":    setup,
		"user":         rec.user,
		"role":         rec.role,
		// The roles by name, for the header (the role above is the old
		// level some cards still go by).
		"roles": rec.principal.Roles,
		// The area overviews the session may open: the console skips the
		// others instead of loading them into a refusal.
		"overviews":    s.openOverviews(rec),
		"source":       rec.principal.Source,
		"permissions":  rec.principal.Permissions,
		"break_glass":  rec.principal.BreakGlass,
		"mfa_enrolled": s.hasFactor(rec.login),
		"can_approve":  rec.role.CanApprove(),
		// The audit log names people: the console hides it from others.
		"can_read_audit": authz.ReadsAudit(rec.principal.Permissions),
		"tls":            s.TLS.Enabled(),
		// The top bar's scope: which node, its role in a cluster, health.
		"node": s.Engine.LoginIdentity(),
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	var rec *sessionRecord
	if c, err := r.Cookie(sessionCookieName); err == nil {
		if rec = s.loadSession(c.Value); rec != nil {
			s.endSession(rec)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/", Expires: time.Unix(0, 0),
	})
	if rec != nil {
		s.Engine.Audit(rec.user, "logout", fmt.Sprintf(`{"source":%q}`, rec.principal.Source), nil)
	}
	// A session that began at the identity provider ends there too: the
	// page is told where to go next.
	to := s.oidcLogoutURL(r.Context(), rec)
	if to == "" {
		to = s.samlLogoutURL(rec)
	}
	if to != "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"logout_url": to})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) gcSessionsLoop(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.gcShared(s.Engine.LeadsCluster())
		}
	}
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// private: the page sits behind the session cookie; no-cache: revalidate
	// by ETag so a new build's asset hashes are picked up on the next load.
	w.Header().Set("Cache-Control", "private, no-cache")
	// A session that has to set up its second factor gets that page and
	// nothing of the console (mfa.go).
	if rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord); rec != nil && rec.enroll {
		_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "mfa-setup", Username: rec.user}))
		return
	}
	s.index.write(w, r)
}

// handleGallery serves the component gallery (docs/decisions/0020-design-system-rollout.md,
// D10): every component of the design guide in every state, drawn from
// fixtures, to compare with the guide's previews. Administrators only;
// nothing links to it.
func (s *Server) handleGallery(w http.ResponseWriter, r *http.Request) {
	if roleFrom(r) != auth.RoleAdmin {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	s.gallery.write(w, r)
}

// ---- snapshot ----

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	data, err := filteredSnapshot(s.buildSnapshot(), s.liveFilterOf(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(data, '\n'))
}

// handleSettings sets what stays the node's own: whether it may write to
// the kernel. Thresholds and integrations are node settings of the model.
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		AllowNetopsWrite bool `json:"allow_netops_write"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.Engine.Settings().Update(func(t *config.Thresholds) { t.AllowNetopsWrite = body.AllowNetopsWrite }); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if nw := s.Engine.Netops(); nw != nil {
		nw.AllowWrites = body.AllowNetopsWrite
	}
	s.Engine.Audit(actorFrom(r), "settings_update",
		fmt.Sprintf(`{"allow_netops_write":%v}`, body.AllowNetopsWrite), nil)
	w.WriteHeader(http.StatusNoContent)
}

func newSessionID() string {
	var b [24]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
