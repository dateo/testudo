package engine

import "time"

// acmeRetry decides when the proxy is started again because a certificate
// it orders by ACME is still not in its store. The proxy orders a missing
// certificate when it starts and otherwise only at its daily renewal check:
// an ACME server, a route or a name that was not there at that moment
// left the certificate out for up to a day. The first retry comes after
// first, then the wait doubles up to most, so a certificate that cannot be
// had does not run into the ACME server's limits; once every certificate
// is there it starts over.
type acmeRetry struct {
	first, most time.Duration
	wait        time.Duration
	since       time.Time // when a certificate was first seen missing
	next        time.Time // the earliest next retry
}

func newACMERetry() *acmeRetry {
	return &acmeRetry{first: 5 * time.Minute, most: time.Hour}
}

// due reports, for one look at the stores, whether the proxy should be
// started again now.
func (r *acmeRetry) due(missing bool, now time.Time) bool {
	if !missing {
		r.since, r.next, r.wait = time.Time{}, time.Time{}, 0
		return false
	}
	if r.since.IsZero() {
		r.since, r.wait = now, r.first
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
