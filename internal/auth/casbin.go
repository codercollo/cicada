package auth

import (
	"bufio"
	"os"
	"path"
	"strings"
	"sync"
)

type PolicyRule struct {
	Subject string
	Object  string
	Action  string
}

type Authorizer struct {
	mu       sync.RWMutex
	policies []PolicyRule
	roles    map[string][]string
}

func NewAuthorizer() *Authorizer {
	return &Authorizer{
		roles: make(map[string][]string),
	}
}

func LoadPolicyCSV(filePath string) (*Authorizer, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	authz := NewAuthorizer()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		switch parts[0] {
		case "p":
			if len(parts) >= 4 {
				authz.AddPolicy(parts[1], parts[2], parts[3])
			}
		case "g":
			if len(parts) >= 3 {
				authz.AddRoleGrouping(parts[1], parts[2])
			}
		}
	}
	return authz, scanner.Err()
}

func (a *Authorizer) AddPolicy(sub, obj, act string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.policies = append(a.policies, PolicyRule{Subject: sub, Object: obj, Action: act})
}

func (a *Authorizer) AddRoleGrouping(user, role string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.roles[user] = append(a.roles[user], role)
}

func (a *Authorizer) Enforce(sub, obj, act string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	subjects := a.expandSubjects(sub)
	for _, p := range a.policies {
		if (p.Action == "*" || p.Action == act) && matchPath(p.Object, obj) {
			for _, s := range subjects {
				if s == p.Subject {
					return true
				}
			}
		}
	}
	return false
}

func (a *Authorizer) expandSubjects(root string) []string {
	seen := map[string]bool{root: true}
	queue := []string{root}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, parent := range a.roles[cur] {
			if !seen[parent] {
				seen[parent] = true
				queue = append(queue, parent)
			}
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	return out
}

func matchPath(pattern, actual string) bool {
	if pattern == actual {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		if strings.HasPrefix(actual, prefix+"/") && !strings.Contains(strings.TrimPrefix(actual, prefix+"/"), "/") {
			return true
		}
	}
	matched, err := path.Match(pattern, actual)
	return err == nil && matched
}
