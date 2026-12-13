package update

import (
	"cmp"
	"fmt"
	"slices"
)

// Member is a cluster member as the update order sees it.
type Member struct {
	ID      string
	Build   string // the version it runs, as it reports it
	InGroup bool
	Healthy bool // it reports its configuration applied
	// Preferred is the preferred (normally active) node of an HA pair;
	// Leader the cluster's leader. Both go last.
	Preferred bool
	Leader    bool
}

// Turn says whether self may install target now. Members go one at a
// time: the standby of an HA pair before the active node, the leader
// last, the others by ID. A member's turn comes when every member before
// it runs target or newer, and every member is in the group and healthy:
// so never two at once, which a pair with fence_on_cluster needs.
func Turn(self string, members []Member, target string) (bool, string) {
	if len(members) == 0 {
		return true, ""
	}
	order := slices.Clone(members)
	rank := func(m Member) int {
		r := 0
		if m.Preferred {
			r++
		}
		if m.Leader {
			r += 2
		}
		return r
	}
	slices.SortFunc(order, func(a, b Member) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.ID, b.ID))
	})
	found := false
	for _, m := range order {
		if m.ID == self {
			found = true
			break
		}
		if Compare(ImageVersion(m.Build), target) < 0 {
			return false, fmt.Sprintf("waiting for member %s to run %s first", m.ID, target)
		}
	}
	if !found {
		return false, "this node is not a member of its cluster's group"
	}
	for _, m := range order {
		if m.ID != self && (!m.InGroup || !m.Healthy) {
			return false, fmt.Sprintf("waiting for member %s to be in the group and healthy", m.ID)
		}
	}
	return true, ""
}
