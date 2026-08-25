package application

import (
	"context"
	"fmt"
	"github.com/example/schema-registry-service/internal/domain"
)

type CreateSchemaCommand struct {
	Namespace     string
	Name          string
	Type          domain.SchemaType
	Compatibility domain.Compatibility
}

func (s *Service) HandleCreateSchema(ctx context.Context, c CreateSchemaCommand) (domain.Schema, error) {
	created, err := s.CreateSchema(ctx, domain.Schema{Namespace: c.Namespace, Name: c.Name, Type: c.Type, Compatibility: c.Compatibility})
	if err != nil {
		return created, fmt.Errorf("create schema command: %v", err)
	}
	return created, nil
}

type GetSchemaQuery struct {
	Namespace string
	Name      string
}

func (s *Service) HandleGetSchema(ctx context.Context, q GetSchemaQuery) (domain.Schema, error) {
	return s.GetSchema(ctx, q.Namespace, q.Name)
}
