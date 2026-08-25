package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type CreateSchemaCommand struct {
	Namespace     string
	Name          string
	Type          domain.SchemaType
	Compatibility domain.Compatibility
}

func (s *Service) HandleCreateSchema(ctx context.Context, c CreateSchemaCommand) (domain.Schema, error) {
	return s.CreateSchema(ctx, domain.Schema{Namespace: c.Namespace, Name: c.Name, Type: c.Type, Compatibility: c.Compatibility})
}

type GetSchemaQuery struct {
	Namespace string
	Name      string
}

func (s *Service) HandleGetSchema(ctx context.Context, q GetSchemaQuery) (domain.Schema, error) {
	return s.GetSchema(ctx, q.Namespace, q.Name)
}
