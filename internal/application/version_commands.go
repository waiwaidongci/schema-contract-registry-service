package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type CreateVersionCommand struct {
	Namespace  string
	Name       string
	Version    int
	Definition string
	References []domain.Reference
}

func (s *Service) HandleCreateVersion(ctx context.Context, c CreateVersionCommand) (domain.SchemaVersion, error) {
	return s.AddVersion(ctx, c.Namespace, c.Name, domain.SchemaVersion{Version: c.Version, Definition: c.Definition, References: c.References})
}

type PublishVersionCommand struct {
	Namespace string
	Name      string
	Version   int
}

func (s *Service) HandlePublishVersion(ctx context.Context, c PublishVersionCommand) (domain.SchemaVersion, error) {
	before, err := s.Version(ctx, c.Namespace, c.Name, c.Version)
	if err != nil {
		return before, err
	}
	_, err = s.Publish(ctx, c.Namespace, c.Name, c.Version)
	return before, err
}
