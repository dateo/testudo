package engine

import "time"

// acmeRetry decides when the proxy is started again because a certificate
// it orders by ACME is still not in its store. The proxy orders a missing
// certificate when it starts and otherwise only at its daily renewal check:
// an ACME server, a route or a name that was not there at that moment
// left the certificate out for up to a day. The first retry comes after
// first, then the wait doubles up to most, so a certificate that cannot be
// had does not run into the ACME server's limits; once every certificate
// is there it starts over, and so does a certificate that goes missing
// beside one that has been missing for long: its first retry is not an
// hour away.
type acmeRetry struct {
	first, most time.Duration
	wait        time.Duration
	since       time.Time       // when a certificate was first seen missing
	next        time.Time       // the earliest next retry
	missing     map[string]bool // the domains missing at the last look
}

func newACMERetry() *acmeRetry {
	return &acmeRetry{first: 5 * time.Minute, most: time.Hour}
}

// due reports, for one look at the stores (the domains missing from
// them), whether the proxy should be started again now.
func (r *acmeRetry) due(missing []string, now time.Time) bool {
	if len(missing) == 0 {
		r.since, r.next, r.wait, r.missing = time.Time{}, time.Time{}, 0, nil
		return false
	}
	fresh := false
	seen := make(map[string]bool, len(missing))
	for _, d := range missing {
		seen[d] = true
		fresh = fresh || !r.missing[d]
	}
	r.missing = seen
	if r.since.IsZero() || fresh {
		if r.since.IsZero() {
			r.since = now
		}
		r.wait = r.first
		r.next = now.Add(r.wait)
		return false
	}
	if now.Before(r.next) {
		return false
	}
	r.wait *= 2
	if r.wait > r.most {
		r.wait = r.most
	}
	r.next = now.Add(r.wait)
	return true
}
