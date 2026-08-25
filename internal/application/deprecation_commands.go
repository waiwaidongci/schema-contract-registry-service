package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type DeprecateVersionCommand struct {
	Namespace string
	Name      string
	Version   int
	Reason    string
}

func (s *Service) HandleDeprecateVersion(ctx context.Context, c DeprecateVersionCommand) (domain.SchemaVersion, error) {
	return s.Deprecate(ctx, c.Namespace, c.Name, c.Version)
}

type LatestPublishedQuery struct {
	Namespace string
	Name      string
}

func (s *Service) HandleLatestPublished(ctx context.Context, q LatestPublishedQuery) (domain.SchemaVersion, error) {
	return s.LatestPublished(ctx, q.Namespace, q.Name)
}
