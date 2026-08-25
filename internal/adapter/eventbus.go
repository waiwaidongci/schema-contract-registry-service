package adapter

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
	"sync"
)

type MemoryEventBus struct {
	mu     sync.RWMutex
	events []domain.Event
}

func NewMemoryEventBus() *MemoryEventBus { return &MemoryEventBus{events: []domain.Event{}} }
func (b *MemoryEventBus) Publish(ctx context.Context, topic string, event any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	e, ok := event.(domain.Event)
	if !ok {
		return nil
	}
	b.mu.Lock()
	b.events = append(b.events, e)
	b.mu.Unlock()
	return nil
}
func (b *MemoryEventBus) Events() []domain.Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return append([]domain.Event(nil), b.events...)
}
