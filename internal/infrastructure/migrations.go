package infrastructure

import (
	"context"
	"fmt"
	"time"
)

type Migrator interface {
	Up(context.Context) error
	Down(context.Context) error
}
type NoopMigrator struct{ AppliedAt time.Time }

func (m *NoopMigrator) Up(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	m.AppliedAt = time.Now()
	return nil
}
func (m *NoopMigrator) Down(ctx context.Context) error {
	if m.AppliedAt.IsZero() {
		return fmt.Errorf("no migrations applied")
	}
	m.AppliedAt = time.Time{}
	return nil
}

type Health struct {
	Name    string
	Healthy bool
	Details map[string]string
}

func (h Health) Check(context.Context) Health { return h }
