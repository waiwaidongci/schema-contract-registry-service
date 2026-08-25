package adapter

import (
	"context"
	"sync"
	"time"
)

type AuditRecord struct {
	Action string
	Fields map[string]any
	At     time.Time
}
type MemoryAudit struct {
	mu      sync.RWMutex
	records []AuditRecord
}

func (a *MemoryAudit) Record(ctx context.Context, action string, fields map[string]any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	a.mu.Lock()
	a.records = append(a.records, AuditRecord{Action: action, Fields: fields, At: time.Now().UTC()})
	a.mu.Unlock()
	return nil
}
func (a *MemoryAudit) List() []AuditRecord {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]AuditRecord(nil), a.records...)
}
