package application

import (
	"context"
	"github.com/example/schema-registry-service/internal/domain"
)

type ReferenceQuery struct {
	Namespace string
	Name      string
	Version   int
}

func (s *Service) References(ctx context.Context, q ReferenceQuery) ([]domain.Reference, error) {
	v, err := s.Version(ctx, q.Namespace, q.Name, q.Version)
	if err != nil {
		return nil, err
	}
	return copyReferences(v.References), nil
}
func (s *Service) HasReferences(ctx context.Context, q ReferenceQuery) (bool, error) {
	refs, err := s.References(ctx, q)
	return len(refs) > 0, err
}

func copyReferences(refs []domain.Reference) []domain.Reference {
	if refs == nil {
		return nil
	}
	out := make([]domain.Reference, len(refs))
	copy(out, refs)
	return out
}
