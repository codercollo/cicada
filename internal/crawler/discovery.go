package crawler

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	MaxURLBytes      = 2048
	MaxCategoryDepth = 3
	MaxNewURLsPerDay = 500
)

type DiscoveryBudget struct {
	MaxDepth       int
	MaxNewPerDay   int
	discoveredDate string
	countToday     int
}

func NewDiscoveryBudget() *DiscoveryBudget {
	return &DiscoveryBudget{
		MaxDepth:     MaxCategoryDepth,
		MaxNewPerDay: MaxNewURLsPerDay,
	}
}

func (b *DiscoveryBudget) Allow(dayKey string, depth int) bool {
	if depth < 0 || depth > b.MaxDepth {
		return false
	}
	if b.discoveredDate != dayKey {
		b.discoveredDate = dayKey
		b.countToday = 0
	}
	if b.countToday >= b.MaxNewPerDay {
		return false
	}
	b.countToday++
	return true
}

func NormalizeDiscoveredURL(baseRaw, candidate string, allowedHosts map[string]bool) (string, error) {
	base, err := url.Parse(baseRaw)
	if err != nil {
		return "", fmt.Errorf("invalid base url: %w", err)
	}
	ref, err := url.Parse(strings.TrimSpace(candidate))
	if err != nil {
		return "", fmt.Errorf("invalid candidate url: %w", err)
	}
	resolved := base.ResolveReference(ref)
	resolved.Fragment = ""

	if resolved.Scheme != "https" {
		return "", fmt.Errorf("scheme must be https, got %q", resolved.Scheme)
	}
	host := strings.ToLower(resolved.Hostname())
	if host == "" || !allowedHosts[host] {
		return "", fmt.Errorf("host %q not in allowed shop list", host)
	}
	out := resolved.String()
	if len(out) > MaxURLBytes {
		return "", fmt.Errorf("url exceeds %d bytes", MaxURLBytes)
	}
	return out, nil
}
