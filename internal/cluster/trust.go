package cluster

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/dateo/testudo/internal/pki"
)

// The trust between members (ADR 0050):
//
//   - Each voter signs with an authority of its own, whose key never
//     leaves it. The trust bundle, the authorities' certificates, is
//     replicated state; removing or demoting a voter drops its authority.
//   - A member's certificate counts only for a current member and only
//     with the key the replicated state records for it, so a copy of an
//     authority's key makes no certificate anyone accepts.
//   - A cluster made before moves without a flag day: the first authority
//     joins the bundle as legacy, the voters add theirs once every member
//     can, everyone renews, and the legacy authority and its replicated
//     key go.

// entryBundle is a member's own copy of the bundle it was given when it
// joined, for the time before it has the replicated state.
const entryBundle = caName + "-bundle"

// entryTrust is this member's own copy of the bundle as it last saw it.
// A member that restarts holds the state of its last snapshot until the
// leader sends it the rest, and must know the leader's authority to take
// it.
const entryTrust = caName + "-trust"

// renewEvery bounds how often a member renews to move to an authority.
const renewEvery = 10 * time.Second

func keyHash(c *x509.Certificate) string {
	sum := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	return hex.EncodeToString(sum[:])
}

func certID(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])
}

// parseCerts reads the certificates of a PEM bundle or chain.
func parseCerts(data []byte) []*x509.Certificate {
	var out []*x509.Certificate
	for rest := data; ; {
		var b *pem.Block
		if b, rest = pem.Decode(rest); b == nil {
			return out
		}
		if c, err := x509.ParseCertificate(b.Bytes); err == nil {
			out = append(out, c)
		}
	}
}

// ownCA is this voter's own authority; its key stays in this member's own
// secret store.
func (m *Manager) ownCA() pki.CA { return pki.CA{Secrets: m.local, Name: caName + "-v-" + m.cfg.ID} }

// legacyCA is the cluster's first authority, as long as this member has
// it. It is made once, by Init, and never again: once it is gone, a member
// signs only with its own.
func (m *Manager) legacyCA() pki.CA {
	return pki.CA{Secrets: m.local, Name: caName, MayCreate: func() bool { return false }}
}

// state is the replicated state, or nil before the member is open.
func (m *Manager) state() *State {
	if n := m.Node(); n != nil {
		return n.State()
	}
	return nil
}

// trustPool is what members' certificates are checked against: the
// bundle, this member's own copy of it, the authority of its own
// certificate and the bundle it got when it joined.
func (m *Manager) trustPool(st *State) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	n := 0
	add := func(pemData []byte) {
		for _, c := range parseCerts(pemData) {
			pool.AddCert(c)
			n++
		}
	}
	if st != nil {
		for _, a := range st.Authorities {
			add(a.Cert)
		}
	}
	for _, a := range m.savedTrust() {
		add(a.Cert)
	}
	if chain, err := m.local.Get(entryNodeCert); err == nil {
		if cs := parseCerts(chain); len(cs) > 1 && cs[len(cs)-1].IsCA {
			pool.AddCert(cs[len(cs)-1])
			n++
		}
	}
	if b, err := m.local.Get(entryBundle); err == nil {
		add(b)
	}
	if n == 0 {
		return nil, errors.New("cluster: this member has no authority certificate")
	}
	return pool, nil
}

// savedTrust is this member's own copy of the bundle.
func (m *Manager) savedTrust() map[string]Authority {
	var out map[string]Authority
	if b, err := m.local.Get(entryTrust); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// authority is what the bundle says of authority id: the replicated state,
// else this member's own copy of it.
func (m *Manager) authority(st *State, id string) Authority {
	if st != nil {
		if a, ok := st.Authorities[id]; ok {
			return a
		}
		if st.Dropped[id] {
			return Authority{}
		}
	}
	return m.savedTrust()[id]
}

// saveTrust keeps this member's copy of the bundle current and, when the
// bundle changed, takes a snapshot, so a restart begins with it.
func (m *Manager) saveTrust(node *Node, st *State) {
	if len(st.Authorities) == 0 {
		return
	}
	data, err := json.Marshal(st.Authorities)
	if err != nil {
		return
	}
	if old, err := m.local.Get(entryTrust); err == nil && bytes.Equal(old, data) {
		return
	}
	if err := m.local.Put(entryTrust, data); err != nil {
		log.Printf("cluster: keeping the trust bundle: %v", err)
		return
	}
	go func() { _ = node.Snapshot() }()
}

// bundlePEM is the bundle as one PEM text, for a joining node.
func (m *Manager) bundlePEM(st *State) []byte {
	var b bytes.Buffer
	if st != nil {
		for _, a := range st.Authorities {
			b.Write(a.Cert)
		}
	}
	return b.Bytes()
}

// verifyPeer accepts a certificate an authority of the bundle issued, that
// has not been revoked and, once the cluster pins keys, that belongs to a
// current member and carries the key recorded for it. Names and addresses
// are not compared: members move.
func (m *Manager) verifyPeer(raw [][]byte, usage x509.ExtKeyUsage) (*x509.Certificate, error) {
	if len(raw) == 0 {
		return nil, errors.New("cluster: no certificate")
	}
	leaf, err := x509.ParseCertificate(raw[0])
	if err != nil {
		return nil, err
	}
	st := m.state()
	pool, err := m.trustPool(st)
	if err != nil {
		return nil, err
	}
	chains, err := leaf.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{usage}})
	if err != nil {
		return nil, fmt.Errorf("cluster: certificate not issued by this cluster: %w", err)
	}
	// A certificate from a voter's active authority counts on its chain: a
	// member that was away while keys were renewed still knows the leader
	// by it. Keys are checked for the rest, the first authority and the
	// retiring ones, whose keys may be copies (a backup, a removed member).
	root := chains[0][len(chains[0])-1]
	if st != nil && m.authority(st, certID(root.Raw)).State == AuthorityActive {
		if _, revoked := st.Revoked[leaf.SerialNumber.Text(16)]; revoked {
			return nil, fmt.Errorf("cluster: the certificate of %s was revoked", leaf.Subject.CommonName)
		}
		if _, ok := st.Members[leaf.Subject.CommonName]; st.Pinned && !ok {
			return nil, fmt.Errorf("cluster: %s is not a member", leaf.Subject.CommonName)
		}
		return leaf, nil
	}
	return m.checkKey(raw)
}

// strictPeer is the check of the leader's own routes (proposals,
// renewals): whoever issued the certificate, it carries the key recorded
// for its member. The leader's state is current, so nobody is cut off by
// it, and a voter's authority makes no certificate for another member.
func (m *Manager) strictPeer(r *http.Request, id string) bool {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return false
	}
	leaf, err := m.checkKey([][]byte{r.TLS.PeerCertificates[0].Raw})
	return err == nil && leaf.Subject.CommonName == id
}

// verifyByKey accepts a member's certificate by its key alone, whoever
// issued it: for a renewal after its authority was dropped. It needs a
// cluster that pins keys.
func (m *Manager) verifyByKey(raw [][]byte) (*x509.Certificate, error) {
	if st := m.state(); st == nil || !st.Pinned {
		return nil, errors.New("cluster: keys are not pinned yet")
	}
	return m.checkKey(raw)
}

// checkKey is what both checks share: the serial is not revoked and, in a
// cluster that pins keys, the certificate names a current member and
// carries its key.
func (m *Manager) checkKey(raw [][]byte) (*x509.Certificate, error) {
	if len(raw) == 0 {
		return nil, errors.New("cluster: no certificate")
	}
	leaf, err := x509.ParseCertificate(raw[0])
	if err != nil {
		return nil, err
	}
	st := m.state()
	if st == nil {
		return leaf, nil
	}
	if _, revoked := st.Revoked[leaf.SerialNumber.Text(16)]; revoked {
		return nil, fmt.Errorf("cluster: the certificate of %s was revoked", leaf.Subject.CommonName)
	}
	if !st.Pinned {
		return leaf, nil
	}
	mem, ok := st.Members[leaf.Subject.CommonName]
	if !ok {
		return nil, fmt.Errorf("cluster: %s is not a member", leaf.Subject.CommonName)
	}
	if h := keyHash(leaf); h != mem.KeyHash && h != mem.PrevKeyHash {
		return nil, fmt.Errorf("cluster: the certificate of %s does not carry its key", leaf.Subject.CommonName)
	}
	return leaf, nil
}

// signer is the authority this member signs with: its own once the bundle
// has it and every member trusts it, else the cluster's first one.
func (m *Manager) signer(st *State) pki.CA {
	if id := activeOf(st, m.cfg.ID); id != "" && m.trustedByAll(st, id) {
		return m.ownCA()
	}
	return m.legacyCA()
}

// activeOf is the ID of member's active authority, or "".
func activeOf(st *State, member string) string {
	if st == nil {
		return ""
	}
	for id, a := range st.Authorities {
		if a.Member == member && a.State == AuthorityActive {
			return id
		}
	}
	return ""
}

// activeIDs are the active authorities of the bundle, sorted.
func activeIDs(st *State) []string {
	var out []string
	if st != nil {
		for id, a := range st.Authorities {
			if a.State == AuthorityActive {
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

// trustedByAll reports whether every member of the Raft configuration
// announced that it trusts authority id. A member that is down holds it
// back; one that left the configuration (cluster recover) does not.
func (m *Manager) trustedByAll(st *State, id string) bool {
	node := m.Node()
	if node == nil {
		return false
	}
	servers, err := node.Servers()
	if err != nil || len(servers) == 0 {
		return false
	}
	for _, s := range servers {
		if !slices.Contains(st.Members[s.ID].Trusts, id) {
			return false
		}
	}
	return true
}

// issued is a certificate the leader signed for a member.
type issued struct {
	Chain   []byte
	Serial  string
	KeyHash string
	Issuer  string
}

// issue signs a member's request with this member's authority.
func (m *Manager) issue(st *State, csr []byte, id string) (issued, error) {
	chain, serial, err := m.signer(st).SignRequest(csr, id, CertValidity)
	if err != nil {
		return issued{}, err
	}
	cs := parseCerts(chain)
	if len(cs) < 2 {
		return issued{}, errors.New("cluster: the signed chain has no authority")
	}
	return issued{Chain: chain, Serial: serial, KeyHash: keyHash(cs[0]), Issuer: certID(cs[len(cs)-1].Raw)}, nil
}

// record writes what the leader signed into a member's record: the key
// and serial before stay good until the next renewal, the ones before
// those are revoked.
func record(mem Member, is issued) (Member, []string) {
	var revoke []string
	if mem.PrevSerial != "" && mem.PrevSerial != mem.Serial {
		revoke = append(revoke, mem.PrevSerial)
	}
	mem.PrevSerial, mem.Serial = mem.Serial, is.Serial
	mem.PrevKeyHash, mem.KeyHash = mem.KeyHash, is.KeyHash
	mem.Issuer = is.Issuer
	return mem, revoke
}

// ownCert is this member's certificate and the authority that issued it.
func (m *Manager) ownCert() (leaf *x509.Certificate, issuer string, err error) {
	chain, err := m.local.Get(entryNodeCert)
	if err != nil {
		return nil, "", err
	}
	cs := parseCerts(chain)
	if len(cs) < 2 {
		return nil, "", errors.New("cluster: this member's chain has no authority")
	}
	return cs[0], certID(cs[len(cs)-1].Raw), nil
}

// allCan reports whether every member, voter or not, is announced and
// runs a build that knows cmd (a command or a capability).
func allCan(st *State, servers []Server, cmd string) bool {
	if len(servers) == 0 {
		return false
	}
	for _, s := range servers {
		mem, ok := st.Members[s.ID]
		if !ok || mem.Commands[cmd] < 1 {
			return false
		}
	}
	return true
}

// moveTrust is the housekeeping of the trust bundle, every round. Every
// step is one proposal and safe to repeat.
func (m *Manager) moveTrust(ctx context.Context, node *Node, st *State) {
	servers, err := node.Servers()
	if err != nil {
		return
	}
	m.saveTrust(node, st)
	voter := map[string]bool{}
	for _, s := range servers {
		if s.Voter {
			voter[s.ID] = true
		}
	}
	if node.IsLeader() {
		m.retire(ctx, st, servers, voter)
	}
	m.dropLegacyKey(node, st)
	if !allCan(st, servers, CmdTrust) {
		return
	}
	legacyID, legacyIn := "", false
	for id, a := range st.Authorities {
		if a.State == AuthorityLegacy {
			legacyID, legacyIn = id, true
		}
	}
	mine := ""
	for id, a := range st.Authorities {
		if a.Member == m.cfg.ID {
			mine = id
		}
	}
	if node.IsLeader() {
		// 1. The first authority joins the bundle before anything else, so
		// the certificates it issued stay good.
		if len(st.Authorities) == 0 {
			if certPEM, err := m.local.Get(caName + "-ca-cert"); err == nil {
				if cs := parseCerts(certPEM); len(cs) == 1 {
					m.proposeTrust(ctx, TrustOp{Add: &Authority{ID: certID(cs[0].Raw), Cert: certPEM, State: AuthorityLegacy}})
				}
			}
			return
		}
		// 2. Retiring authorities: retire, above, which does not wait for
		// every member's build.
		// 3. Keys are pinned once every member's is recorded.
		if !st.Pinned {
			all := true
			for _, s := range servers {
				if st.Members[s.ID].KeyHash == "" {
					all = false
				}
			}
			if all {
				m.proposeTrust(ctx, TrustOp{Pin: true})
			}
		}
		// 4. The first authority goes once no member's certificate is from
		// it any more, and its key leaves every member.
		if legacyIn && st.Pinned && mine != "" {
			moved := !issuerInUse(st, servers, legacyID)
			for _, s := range servers {
				if st.Members[s.ID].Issuer == "" {
					moved = false
				}
			}
			if moved {
				log.Printf("cluster: every member moved to the voters' authorities; the first authority leaves the trust bundle")
				_ = m.proposeTrust(ctx, TrustOp{Remove: legacyID})
			}
		}
		// 5. A leader whose own authority not every member trusts, now
		// that the first one is gone, cannot sign: it hands leadership to
		// a voter that can (after the failover of an HA pair, the partner
		// that took the vote of a voter that is down).
		m.handOver(node, st, servers, legacyIn)
	}
	// A voter brings its own authority once the bundle exists (again,
	// when it votes again after it retired). One that left the bundle is
	// never taken back: the voter makes a new one.
	if voter[m.cfg.ID] && (mine == "" || st.Authorities[mine].State != AuthorityActive) && len(st.Authorities) > 0 {
		certPEM, err := m.ownCA().Certificate()
		if cs := parseCerts(certPEM); err == nil && len(cs) == 1 && st.Dropped[certID(cs[0].Raw)] {
			own := m.ownCA().Name
			_ = m.local.Delete(own + "-ca-key")
			_ = m.local.Delete(own + "-ca-cert")
			certPEM, err = m.ownCA().Certificate()
		}
		if err == nil {
			if cs := parseCerts(certPEM); len(cs) == 1 {
				m.proposeTrust(ctx, TrustOp{Add: &Authority{ID: certID(cs[0].Raw), Member: m.cfg.ID, Cert: certPEM, State: AuthorityActive}})
			}
		}
	}
	// A member whose certificate is not from an active authority renews,
	// once the leader signs with its own.
	if st.Pinned && time.Since(m.lastMove) > renewEvery {
		_, issuer, err := m.ownCert()
		leaderActive := false
		if lid, _ := node.Leader(); lid != "" {
			if id := activeOf(st, lid); id != "" && m.trustedByAll(st, id) {
				leaderActive = true
			}
		}
		if err == nil && leaderActive && st.Authorities[issuer].State != AuthorityActive {
			m.lastMove = time.Now()
			if err := m.Renew(ctx); err != nil {
				log.Printf("cluster: renewing to move to the voters' authorities: %v", err)
			}
		}
	}
}

// retire moves the authority of a member that no longer votes to
// retiring: trusted until no member's certificate is from it, then out of
// the bundle. A retired authority's key makes nothing anyone accepts, as
// its certificates are checked by key.
func (m *Manager) retire(ctx context.Context, st *State, servers []Server, voter map[string]bool) {
	for id, a := range st.Authorities {
		if a.Member != "" && !voter[a.Member] && a.State == AuthorityActive {
			log.Printf("cluster: %s no longer votes; its authority retires", a.Member)
			r := a
			r.State = AuthorityRetiring
			_ = m.proposeTrust(ctx, TrustOp{Add: &r})
		}
		if a.State == AuthorityRetiring && !issuerInUse(st, servers, id) {
			log.Printf("cluster: no member's certificate is from the authority of %s any more; it leaves the trust bundle", a.Member)
			_ = m.proposeTrust(ctx, TrustOp{Remove: id})
		}
	}
}

// dropLegacyKey takes the first authority's key away for good once it left
// the bundle: the leader from the replicated secrets (again, if a leader
// change came between), every member from its own store (a member that
// caught up by a snapshot was never told to delete it).
func (m *Manager) dropLegacyKey(node *Node, st *State) {
	if !st.Pinned || len(st.Authorities) == 0 {
		return
	}
	for _, a := range st.Authorities {
		if a.State == AuthorityLegacy {
			return
		}
	}
	for _, name := range []string{entryCAKey, entryCACert} {
		if _, replicated := st.Secrets[name]; replicated {
			if node.IsLeader() {
				_ = node.PutSecret(name, nil, true)
			}
			continue
		}
		if m.local.Has(name) {
			if err := m.local.Delete(name); err != nil {
				log.Printf("cluster: deleting the first authority's %s: %v", name, err)
			}
		}
	}
}

// handOver passes leadership on when this leader cannot sign.
func (m *Manager) handOver(node *Node, st *State, servers []Server, legacyIn bool) {
	if legacyIn || m.local.Has(entryCAKey) || time.Since(m.lastMove) < renewEvery {
		return
	}
	if id := activeOf(st, m.cfg.ID); id != "" && m.trustedByAll(st, id) {
		return
	}
	for _, s := range servers {
		if s.ID == m.cfg.ID || !s.Voter {
			continue
		}
		if id := activeOf(st, s.ID); id != "" && m.trustedByAll(st, id) {
			m.lastMove = time.Now()
			log.Printf("cluster: not every member trusts this leader's authority; leadership goes to %s", s.ID)
			if err := node.TransferLeadershipTo(s.ID, s.Addr); err != nil {
				log.Printf("cluster: handing leadership to %s: %v", s.ID, err)
			}
			return
		}
	}
}

// issuerInUse reports whether a member's certificate is from authority id.
func issuerInUse(st *State, servers []Server, id string) bool {
	for _, s := range servers {
		mem := st.Members[s.ID]
		if mem.Issuer == id {
			return true
		}
	}
	return false
}

func (m *Manager) proposeTrust(ctx context.Context, op TrustOp) error {
	c, err := command(CmdTrust, SystemActor, op)
	if err == nil {
		err = m.propose(ctx, c)
	}
	if err != nil {
		log.Printf("cluster: trust bundle: %v", err)
	}
	return err
}

// memberTrust decides what a member that does not lead may propose about
// the bundle: adding its own authority, once, while it votes.
func (m *Manager) memberTrust(node *Node, from string, op TrustOp) error {
	if op.Remove != "" || op.Pin || op.SignIns || op.Add == nil {
		return errors.New("only the leader changes the trust bundle")
	}
	a := *op.Add
	if a.Member != from || a.State != AuthorityActive {
		return errors.New("a member adds its own authority only")
	}
	cs := parseCerts(a.Cert)
	if len(cs) != 1 || !cs[0].IsCA || cs[0].CheckSignatureFrom(cs[0]) != nil || certID(cs[0].Raw) != a.ID {
		return errors.New("not a self-signed authority")
	}
	servers, err := node.Servers()
	if err != nil {
		return err
	}
	votes := false
	for _, s := range servers {
		if s.ID == from && s.Voter {
			votes = true
		}
	}
	if !votes {
		return errors.New("only a voter has an authority")
	}
	st := node.State()
	if len(st.Authorities) == 0 {
		return errors.New("the first authority joins the bundle first")
	}
	if st.Dropped[a.ID] {
		return errors.New("that authority left the bundle")
	}
	if have, ok := st.Authorities[a.ID]; ok && (have.Member != from || have.State == AuthorityLegacy) {
		return errors.New("that authority is another's")
	}
	if legacy, err := m.local.Get(entryCACert); err == nil {
		if cs := parseCerts(legacy); len(cs) == 1 && certID(cs[0].Raw) == a.ID {
			return errors.New("that authority is the cluster's first")
		}
	}
	for _, have := range st.Authorities {
		if have.Member == from && have.State == AuthorityActive {
			return errors.New("the member has its authority")
		}
	}
	return nil
}
