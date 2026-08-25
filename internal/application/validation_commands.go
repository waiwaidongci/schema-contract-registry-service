package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type ValidatePayloadCommand struct {
	Namespace string
	Name      string
	Version   int
	Payload   map[string]any
}

func (s *Service) HandleValidation(ctx context.Context, c ValidatePayloadCommand) (domain.ValidationResult, error) {
	return s.Validate(context.Background(), c.Namespace, c.Name, c.Version, c.Payload)
}

type CheckCompatibilityCommand struct {
	Namespace      string
	Name           string
	AgainstVersion int
	Definition     string
}

func (s *Service) HandleCompatibility(ctx context.Context, c CheckCompatibilityCommand) (domain.CompatibilityResult, error) {
	return s.CheckCompatibility(ctx, c.Namespace, c.Name, c.AgainstVersion, c.Definition)
}
