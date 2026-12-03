package paypocket

import (
	"context"
	"net/netip"
)

type clientIPKey struct{}

// WithClientIP returns a copy of ctx whose wallet logs record ip, for queued
// jobs and commands that act for a client.
func WithClientIP(ctx context.Context, ip netip.Addr) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// ClientIP returns the IP that ctx's wallet logs record: the one from
// [WithClientIP], or else the client IP of the request that ctx is.
func ClientIP(ctx context.Context) *netip.Addr {
	if ip, ok := ctx.Value(clientIPKey{}).(netip.Addr); ok {
		return &ip
	}

	request, ok := ctx.(interface{ IP() string })
	if !ok {
		return nil
	}

	ip, err := netip.ParseAddr(request.IP())
	if err != nil {
		return nil
	}

	return &ip
}
