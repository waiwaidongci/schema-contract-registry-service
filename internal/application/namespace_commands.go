package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type CreateNamespaceCommand struct {
	Name        string
	Description string
}

func (s *Service) HandleCreateNamespace(ctx context.Context, c CreateNamespaceCommand) (domain.Namespace, error) {
	return s.CreateNamespace(ctx, domain.Namespace{Name: c.Name, Description: c.Description})
}

type ListNamespaceQuery struct{}

func (s *Service) HandleListNamespaces(ctx context.Context, q ListNamespaceQuery) ([]domain.Namespace, error) {
	return s.ListNamespaces(context.Background())
}
