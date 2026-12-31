package adapter

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrUnknownAdapter = errors.New("unknown shop adapter")
	ErrHostMismatch   = errors.New("url host does not match shop")
)

type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
}

func NewRegistry() *Registry {
	return &Registry{adapters: make(map[string]Adapter)}
}

func (r *Registry) Register(a Adapter) error {
	if a == nil || a.Key() == "" {
		return fmt.Errorf("adapter and key are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters[a.Key()] = a
	return nil
}

func (r *Registry) Get(key string) (Adapter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[key]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownAdapter, key)
	}
	return a, nil
}
