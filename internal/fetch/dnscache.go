package fetch

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"time"
)

type dnsEntry struct {
	addrs     []netip.Addr
	expiresAt time.Time
}

type DNSCache struct {
	mu       sync.RWMutex
	ttl      time.Duration
	resolver *net.Resolver
	entries  map[string]dnsEntry
}

func NewDNSCache(ttl time.Duration, resolver *net.Resolver) *DNSCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	return &DNSCache{
		ttl:      ttl,
		resolver: resolver,
		entries:  make(map[string]dnsEntry),
	}
}

func IsBlockedIP(ip netip.Addr) bool {
	if !ip.IsValid() {
		return true
	}
	ip = ip.Unmap()
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

func (c *DNSCache) LookupPublic(ctx context.Context, host string) ([]netip.Addr, error) {
	now := time.Now().UTC()

	c.mu.RLock()
	if entry, ok := c.entries[host]; ok && now.Before(entry.expiresAt) {
		c.mu.RUnlock()
		return entry.addrs, nil
	}
	c.mu.RUnlock()

	ips, err := c.resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("dns lookup %s: %w", host, err)
	}

	publicAddrs := make([]netip.Addr, 0, len(ips))
	for _, ip := range ips {
		addr, ok := netip.AddrFromSlice(ip.IP)
		if !ok {
			continue
		}
		addr = addr.Unmap()
		if IsBlockedIP(addr) {
			return nil, fmt.Errorf("blocked address %s for host %s", addr, host)
		}
		publicAddrs = append(publicAddrs, addr)
	}
	if len(publicAddrs) == 0 {
		return nil, fmt.Errorf("no public addresses for host %s", host)
	}

	c.mu.Lock()
	c.entries[host] = dnsEntry{addrs: publicAddrs, expiresAt: now.Add(c.ttl)}
	c.mu.Unlock()
	return publicAddrs, nil
}
