package infrastructure

import (
	"context"
	"sync"
)

type Check func(context.Context) error
type Readiness struct {
	mu     sync.RWMutex
	checks map[string]Check
}

func NewReadiness() *Readiness { return &Readiness{checks: map[string]Check{}} }
func (r *Readiness) Register(name string, check Check) {
	r.mu.Lock()
	r.checks[name] = check
	r.mu.Unlock()
}
func (r *Readiness) Run(ctx context.Context) map[string]error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]error{}
	for name, check := range r.checks {
		out[name] = check(ctx)
	}
	return out
}
func (r *Readiness) Ready(ctx context.Context) bool {
	for _, err := range r.Run(ctx) {
		if err != nil {
			return false
		}
	}
	return true
}
