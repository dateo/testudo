package confapi

import (
	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// Some objects carry an authority the configuration API must not hand out:
// an access grant is the outcome of an approved request (or break-glass),
// an API token's hash and permissions are what lets someone in, a wall
// display's hash is the secret a paired screen holds. Their own routes make
// them (the access request flow, POST /api/v1/tokens, the wall pairing);
// the generic routes, change sets, revert and import may only delete them,
// and may change the fields that give no authority.

// serverOwnedCreate names the route that creates each such kind.
var serverOwnedCreate = map[model.Kind]string{
	model.KindAccessGrant: "an access grant comes from an approved access request; delete it to revoke it",
	model.KindAPIToken:    "create API tokens with POST /api/v1/tokens",
	model.KindWallDisplay: "pair wall displays with POST /api/v1/wall-displays/pair",
	// A device's key renews tokens that act as its user (ADR 0042).
	model.KindMobileDevice: "pair phones from the Testudo app (POST /api/v1/me/devices/pair, then the app claims the code)",
	// Deleting a device certificate revokes its serial: a record made by
	// hand could revoke any certificate of the authority.
	model.KindDeviceCertificate: "a device certificate comes from setting a device up at a captive portal; delete it to revoke it",
}

// systemMade are the server-owned kinds a member's engine writes as the
// actor system through the leader: the grant of an approved request, the
// certificate of a device set up at a captive portal.
var systemMade = map[model.Kind]bool{model.KindAccessGrant: true, model.KindDeviceCertificate: true}

// checkServerOwned refuses an op that creates a server-owned object, or that
// changes the fields of one that only the server sets.
func checkServerOwned(id Identity, st *confstore.State, op confstore.Op) error {
	// The built-in roles are generated from the code (ADR P3): copy one
	// to change it.
	if op.Kind == model.KindRole && op.Type != confstore.OpCreate {
		if cur, ok := st.Get(op.Kind, op.ID); ok && identity.IsBuiltinRole(cur.GetMeta().Name) {
			return &forbidden{"built-in roles are read-only: make a copy under another name to change it"}
		}
	}
	why, owned := serverOwnedCreate[op.Kind]
	if owned && id.System && systemMade[op.Kind] {
		return nil
	}
	if !owned || op.Type == confstore.OpDelete {
		return nil
	}
	if op.Type == confstore.OpCreate {
		return &forbidden{why}
	}
	cur, ok := st.Get(op.Kind, op.ID)
	if !ok {
		return &forbidden{why}
	}
	next, err := model.Decode(op.Kind, op.Object)
	if err != nil {
		return bad("%v", err)
	}
	switch c := cur.(type) {
	case *model.AccessGrant:
		return &forbidden{"an access grant is changed by a new access request, not edited; delete it to revoke it"}
	case *model.APIToken:
		n := next.(*model.APIToken)
		if id.Token {
			return &forbidden{"a token cannot change tokens; log in"}
		}
		if n.Owner != c.Owner || n.Hash != c.Hash {
			return &forbidden{"a token's owner and hash are set when it is created"}
		}
		for _, p := range n.Permissions {
			if !authz.Within(id.Permissions, p, SiteOf(st)) {
				return &forbidden{"you do not hold " + p + " yourself"}
			}
		}
	case *model.WallDisplay:
		n := next.(*model.WallDisplay)
		if n.Hash != c.Hash || n.PairedBy != c.PairedBy {
			return &forbidden{"a wall display's secret and pairing are set when it is paired"}
		}
	case *model.MobileDevice:
		// A new key or another user would hand the phone's sign-in to
		// whoever holds the new key: pair again instead.
		n := next.(*model.MobileDevice)
		if n.User != c.User || n.PublicKey != c.PublicKey || n.Platform != c.Platform {
			return &forbidden{"a phone's user, key and platform are set when it is paired: only its name, description and whether it is disabled change"}
		}
	case *model.DeviceCertificate:
		if !sameDeviceCert(next.(*model.DeviceCertificate), c) {
			return &forbidden{"a device certificate is what was issued: only its description and labels change; delete it to revoke it"}
		}
	}
	return nil
}

// keepServerOwned copies the server-set fields of the current object into
// an update, the way masked secrets are kept, so a client that sends the
// object back as it read it (with the hash masked) changes nothing there.
func keepServerOwned(e, cur model.Entity) {
	switch n := e.(type) {
	case *model.APIToken:
		c := cur.(*model.APIToken)
		n.Owner, n.Hash = c.Owner, c.Hash
	case *model.WallDisplay:
		c := cur.(*model.WallDisplay)
		n.Hash, n.PairedBy = c.Hash, c.PairedBy
	case *model.MobileDevice:
		c := cur.(*model.MobileDevice)
		n.User, n.PublicKey, n.Platform = c.User, c.PublicKey, c.Platform
	case *model.DeviceCertificate:
		c := cur.(*model.DeviceCertificate)
		n.User, n.Network, n.Portal, n.Device, n.Serial, n.NotAfter = c.User, c.Network, c.Portal, c.Device, c.Serial, c.NotAfter
	}
}

func sameDeviceCert(a, b *model.DeviceCertificate) bool {
	sameTime := (a.NotAfter == nil) == (b.NotAfter == nil) && (a.NotAfter == nil || a.NotAfter.Equal(*b.NotAfter))
	return a.User == b.User && a.Network == b.Network && a.Portal == b.Portal && a.Device == b.Device && a.Serial == b.Serial && sameTime
}

// withoutServerOwned drops the creates and updates of server-owned objects
// from an imported snapshot: a restored backup must not bring back a grant,
// a revoked token or a screen's secret. Deletes stay. It returns how many
// it dropped.
func withoutServerOwned(ops []confstore.Op) ([]confstore.Op, int) {
	out := ops[:0:0]
	dropped := 0
	for _, op := range ops {
		if _, owned := serverOwnedCreate[op.Kind]; owned && op.Type != confstore.OpDelete {
			dropped++
			continue
		}
		out = append(out, op)
	}
	return out, dropped
}
