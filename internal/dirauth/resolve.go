package dirauth

import (
	"context"
	"fmt"
	"net"
)

// resolveHostPort turns host:port into address:port through r, for a
// client that dials by itself. Without r, or for an address, it is left
// as it is.
func resolveHostPort(ctx context.Context, r *net.Resolver, hostport string) (string, error) {
	if r == nil {
		return hostport, nil
	}
	host, port, err := net.SplitHostPort(hostport)
	if err != nil || net.ParseIP(host) != nil {
		return hostport, nil
	}
	addrs, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("%s has no address", host)
	}
	return net.JoinHostPort(addrs[0].IP.String(), port), nil
}
