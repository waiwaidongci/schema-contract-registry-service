package application

import (
	"context"
	"fmt"
	"github.com/example/schema-registry-service/internal/domain"
	"sort"
	"strings"
	"time"
)

type Query struct {
	Namespace string
	Name      string
	Status    domain.SchemaStatus
	Type      domain.SchemaType
	Offset    int
	Limit     int
}

func (q Query) Normalize() Query {
	q.Namespace = strings.TrimSpace(q.Namespace)
	q.Name = strings.TrimSpace(q.Name)
	if q.Limit <= 0 {
		q.Limit = 50
	}
	if q.Limit > 500 {
		q.Limit = 500
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	return q
}

type QueryResult struct {
	Schemas []domain.Schema
	Total   int
	Offset  int
	Limit   int
}

func (s *Service) Search(ctx context.Context, q Query) (QueryResult, error) {
	q = q.Normalize()
	items, err := s.repo.ListSchemas(ctx, q.Namespace)
	if err != nil {
		return QueryResult{}, err
	}
	filtered := make([]domain.Schema, 0, len(items))
	for _, x := range items {
		if q.Name != "" && !strings.Contains(x.Name, q.Name) {
			continue
		}
		if q.Type != "" && x.Type != q.Type {
			continue
		}
		filtered = append(filtered, x)
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Name < filtered[j].Name })
	total := len(filtered)
	start := q.Offset
	if start > total {
		start = total
	}
	end := start + q.Limit
	if end > total {
		end = total
	}
	return QueryResult{Schemas: filtered[start:end], Total: total, Offset: start, Limit: q.Limit}, nil
}
func (s *Service) EnsurePublished(ctx context.Context, ns, name string, n int) (domain.SchemaVersion, error) {
	v, err := s.Version(ctx, ns, name, n)
	if err != nil {
		return v, err
	}
	if v.Status != domain.StatusPublished {
		return v, fmt.Errorf("version is not published")
	}
	return v, nil
}
func (s *Service) LatestPublished(ctx context.Context, ns, name string) (domain.SchemaVersion, error) {
	vs, err := s.Versions(ctx, ns, name)
	if err != nil {
		return domain.SchemaVersion{}, err
	}
	var latest domain.SchemaVersion
	for _, v := range vs {
		if v.Status == domain.StatusPublished && (latest.Version == 0 || v.Version > latest.Version) {
			latest = v
		}
	}
	if latest.Version == 0 {
		return latest, domain.ErrNotFound
	}
	return latest, nil
}
func (s *Service) ValidateReferences(ctx context.Context, ns, name string, n int) ([]domain.Reference, error) {
	v, err := s.Version(ctx, ns, name, n)
	if err != nil {
		return nil, err
	}
	if err := s.validateReferences(ctx, v.References); err != nil {
		return nil, err
	}
	return copyReferences(v.References), nil
}
func (s *Service) CompareWithLatest(ctx context.Context, ns, name string, newDef string) (domain.CompatibilityResult, error) {
	v, err := s.LatestPublished(ctx, ns, name)
	if err != nil {
		return domain.CompatibilityResult{}, err
	}
	return s.CheckCompatibility(ctx, ns, name, v.Version, newDef)
}
func (s *Service) RetireOldVersions(ctx context.Context, ns, name string, keep int) error {
	if keep < 1 {
		return fmt.Errorf("keep must be positive")
	}
	vs, err := s.Versions(ctx, ns, name)
	if err != nil {
		return err
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].Version > vs[j].Version })
	for i := keep; i < len(vs); i++ {
		if vs[i].Status == domain.StatusPublished {
			vs[i].Status = domain.StatusDeprecated
			if _, err := s.Deprecate(ctx, ns, name, vs[i].Version); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Service) Health(ctx context.Context) map[string]any {
	return map[string]any{"service": "schema-registry", "time": time.Now().UTC(), "dependencies": map[string]string{"repository": "up", "comparator": "up"}}
}

type BatchValidation struct {
	Version int
	Payload map[string]any
}
type BatchValidationResult struct {
	Version int
	Result  domain.ValidationResult
}

func (s *Service) ValidateBatch(ctx context.Context, ns, name string, items []BatchValidation) ([]BatchValidationResult, error) {
	out := make([]BatchValidationResult, 0, len(items))
	for _, item := range items {
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		default:
		}
		r, err := s.Validate(ctx, ns, name, item.Version, item.Payload)
		if err != nil {
			return out, err
		}
		out = append(out, BatchValidationResult{Version: item.Version, Result: r})
	}
	return out, nil
}
