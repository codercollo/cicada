package fetch

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RobotsPolicy struct {
	Allowed    bool
	CrawlDelay time.Duration
	PauseShop  bool
	FetchedAt  time.Time
	ExpiresAt  time.Time
	Disallowed []string
}

type RobotsCache struct {
	mu        sync.RWMutex
	client    *http.Client
	userAgent string
	ttl       time.Duration
	entries   map[string]RobotsPolicy
}

func NewRobotsCache(client *http.Client, userAgent string, ttl time.Duration) *RobotsCache {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &RobotsCache{
		client:    client,
		userAgent: strings.ToLower(userAgent),
		ttl:       ttl,
		entries:   make(map[string]RobotsPolicy),
	}
}

func (c *RobotsCache) Policy(ctx context.Context, origin string) (RobotsPolicy, error) {
	now := time.Now().UTC()

	c.mu.RLock()
	if p, ok := c.entries[origin]; ok && now.Before(p.ExpiresAt) {
		c.mu.RUnlock()
		return p, nil
	}
	c.mu.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(origin, "/")+"/robots.txt", nil)
	if err != nil {
		return RobotsPolicy{}, err
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return RobotsPolicy{}, fmt.Errorf("fetch robots.txt: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 500 {
		p := RobotsPolicy{
			Allowed:   false,
			PauseShop: true,
			FetchedAt: now,
			ExpiresAt: now.Add(5 * time.Minute),
		}
		c.store(origin, p)
		return p, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		p := RobotsPolicy{
			Allowed:   true,
			FetchedAt: now,
			ExpiresAt: now.Add(c.ttl),
		}
		c.store(origin, p)
		return p, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return RobotsPolicy{}, err
	}
	p := ParseRobots(string(body), c.userAgent)
	p.Allowed = true
	p.FetchedAt = now
	p.ExpiresAt = now.Add(c.ttl)
	c.store(origin, p)
	return p, nil
}

func (c *RobotsCache) store(origin string, p RobotsPolicy) {
	c.mu.Lock()
	c.entries[origin] = p
	c.mu.Unlock()
}

func (p RobotsPolicy) AllowsPath(path string) bool {
	if p.PauseShop || !p.Allowed {
		return false
	}
	for _, prefix := range p.Disallowed {
		if prefix == "/" || (prefix != "" && strings.HasPrefix(path, prefix)) {
			return false
		}
	}
	return true
}

func ParseRobots(content, userAgent string) RobotsPolicy {
	var policy RobotsPolicy
	active := false
	wildcardActive := false
	var wildcardDisallowed []string
	var wildcardDelay time.Duration

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		directive := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch directive {
		case "user-agent":
			ua := strings.ToLower(value)
			active = userAgent != "" && strings.Contains(ua, userAgent)
			if ua == "*" {
				wildcardActive = true
			}
		case "disallow":
			if active {
				policy.Disallowed = append(policy.Disallowed, value)
			} else if wildcardActive {
				wildcardDisallowed = append(wildcardDisallowed, value)
			}
		case "crawl-delay":
			if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 {
				delay := time.Duration(secs * float64(time.Second))
				if active && delay > policy.CrawlDelay {
					policy.CrawlDelay = delay
				} else if wildcardActive && delay > wildcardDelay {
					wildcardDelay = delay
				}
			}
		}
	}

	if len(policy.Disallowed) == 0 && len(wildcardDisallowed) > 0 {
		policy.Disallowed = wildcardDisallowed
	}
	if policy.CrawlDelay == 0 {
		policy.CrawlDelay = wildcardDelay
	}
	return policy
}
