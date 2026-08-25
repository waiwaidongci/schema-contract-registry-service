package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type EventPublisher interface {
	Publish(context.Context, string, any) error
}
type AuditSink interface {
	Record(context.Context, string, map[string]any) error
}
type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, string, any) error { return nil }

type NoopAudit struct{}

func (NoopAudit) Record(context.Context, string, map[string]any) error { return nil }

type ServiceDependencies struct {
	Namespaces domain.NamespaceRepository
	Schemas    domain.SchemaRepository
	Comparator domain.Comparator
	Events     EventPublisher
	Audit      AuditSink
}
