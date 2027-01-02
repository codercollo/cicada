package fetch

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"sync"
)

var (
	ErrSchemeNotAllowed = errors.New("only https urls are allowed")
	ErrHostNotAllowed   = errors.New("host is not in allowed shops")
	ErrBlockedIP        = errors.New("resolved ip is private, loopback, or link-local")
)

type Guard struct {
	mu           sync.RWMutex
	allowedHosts map[string]struct{}
	maxURLLen    int
	allowPrivate bool
	allowHTTP    bool
	lookupIP     func(ctx context.Context, host string) ([]net.IP, error)
}

func NewGuard(allowedHosts []string, maxURLLen int) *Guard {
	if maxURLLen <= 0 {
		maxURLLen = 2048
	}
	set := make(map[string]struct{}, len(allowedHosts))
	for _, h := range allowedHosts {
		set[strings.ToLower(strings.TrimSpace(h))] = struct{}{}
	}
	return &Guard{
		allowedHosts: set,
		maxURLLen:    maxURLLen,
		lookupIP: func(ctx context.Context, host string) ([]net.IP, error) {
			return net.DefaultResolver.LookupIP(ctx, "ip", host)
		},
	}

}

// NewGuardWithOptions is intended for local fixture environments only. Production
// callers should use NewGuard so HTTPS and SSRF protections remain enabled.
func NewGuardWithOptions(allowedHosts []string, maxURLLen int, allowPrivate, allowHTTP bool) *Guard {
	g := NewGuard(allowedHosts, maxURLLen)
	g.allowPrivate = allowPrivate
	g.allowHTTP = allowHTTP
	return g
}

func (g *Guard) SetAllowedHosts(hosts []string) {
	set := make(map[string]struct{}, len(hosts))
	for _, h := range hosts {
		set[strings.ToLower(strings.TrimSpace(h))] = struct{}{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.allowedHosts = set
}

func (g *Guard) ValidateURL(ctx context.Context, rawURL string) (*url.URL, []netip.Addr, error) {
	if len(rawURL) > g.maxURLLen {
		return nil, nil, fmt.Errorf("url exceeds max length %d", g.maxURLLen)
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse url: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") && !(g.allowHTTP && strings.EqualFold(u.Scheme, "http")) {
		return nil, nil, ErrSchemeNotAllowed
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return nil, nil, ErrHostNotAllowed
	}

	g.mu.RLock()
	_, ok := g.allowedHosts[host]
	g.mu.RUnlock()
	if !ok {
		return nil, nil, fmt.Errorf("%w: %s", ErrHostNotAllowed, host)
	}

	ips, err := g.lookupIP(ctx, host)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve %s: %w", host, err)
	}
	addrs := make([]netip.Addr, 0, len(ips))
	for _, ip := range ips {
		addr, ok := netip.AddrFromSlice(ip)
		if !ok {
			continue
		}
		addr = addr.Unmap()
		if !g.allowPrivate && isBlockedAddr(addr) {
			return nil, nil, fmt.Errorf("%w: %s", ErrBlockedIP, addr)
		}
		addrs = append(addrs, addr)
	}
	if len(addrs) == 0 {
		return nil, nil, fmt.Errorf("no usable ip addresses for %s", host)
	}
	return u, addrs, nil
}

func isBlockedAddr(addr netip.Addr) bool {
	return addr.IsPrivate() ||
		addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified()
}
