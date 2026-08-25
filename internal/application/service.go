package application

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/example/schema-registry-service/internal/domain"
	"strings"
	"time"
)

type Service struct {
	ns   domain.NamespaceRepository
	repo domain.SchemaRepository
	cmp  domain.Comparator
	now  func() time.Time
}

func NewService(ns domain.NamespaceRepository, repo domain.SchemaRepository, cmp domain.Comparator) *Service {
	return &Service{ns: ns, repo: repo, cmp: cmp, now: time.Now}
}
func (s *Service) CreateNamespace(ctx context.Context, n domain.Namespace) (domain.Namespace, error) {
	n.Name = strings.TrimSpace(n.Name)
	if err := n.Validate(); err != nil {
		return n, err
	}
	n.ID = newID("ns")
	n.CreatedAt = s.now()
	if err := s.ns.CreateNamespace(ctx, n); err != nil {
		return n, fmt.Errorf("create namespace: %w", err)
	}
	return n, nil
}
func (s *Service) ListNamespaces(ctx context.Context) ([]domain.Namespace, error) {
	return s.ns.ListNamespaces(ctx)
}
func (s *Service) CreateSchema(ctx context.Context, v domain.Schema) (domain.Schema, error) {
	if err := v.Validate(); err != nil {
		return v, err
	}
	if _, err := s.ns.GetNamespace(ctx, v.Namespace); err != nil {
		return v, fmt.Errorf("namespace: %w", err)
	}
	v.ID = newID("sch")
	v.CreatedAt = s.now()
	v.UpdatedAt = v.CreatedAt
	if err := s.repo.CreateSchema(ctx, v); err != nil {
		return v, fmt.Errorf("create schema: %w", err)
	}
	return v, nil
}
func (s *Service) ListSchemas(ctx context.Context, ns string) ([]domain.Schema, error) {
	return s.repo.ListSchemas(ctx, ns)
}
func (s *Service) GetSchema(ctx context.Context, ns, name string) (domain.Schema, error) {
	return s.repo.GetSchema(ctx, ns, name)
}
func (s *Service) AddVersion(ctx context.Context, ns, name string, v domain.SchemaVersion) (domain.SchemaVersion, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return v, fmt.Errorf("schema: %w", err)
	}
	if v.Version == 0 {
		versions, _ := s.repo.ListVersions(ctx, schema.ID)
		v.Version = len(versions) + 1
	}
	v.SchemaID = schema.ID
	if err = v.Validate(); err != nil {
		return v, err
	}
	if _, err := s.repo.GetVersion(ctx, schema.ID, v.Version); err == nil {
		return v, fmt.Errorf("%w: version exists", domain.ErrConflict)
	}
	v.ID = newID("ver")
	v.Status = domain.StatusDraft
	now := s.now()
	v.CreatedAt = &now
	if err := s.repo.CreateVersion(ctx, schema.ID, v); err != nil {
		return v, fmt.Errorf("create version: %w", err)
	}
	return v, nil
}
func (s *Service) Versions(ctx context.Context, ns, name string) ([]domain.SchemaVersion, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return nil, err
	}
	return s.repo.ListVersions(ctx, schema.ID)
}
func (s *Service) Version(ctx context.Context, ns, name string, n int) (domain.SchemaVersion, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return domain.SchemaVersion{}, err
	}
	return s.repo.GetVersion(ctx, schema.ID, n)
}
func (s *Service) Publish(ctx context.Context, ns, name string, n int) (domain.SchemaVersion, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return domain.SchemaVersion{}, err
	}
	v, err := s.repo.GetVersion(ctx, schema.ID, n)
	if err != nil {
		return v, err
	}
	if v.Status == domain.StatusPublished {
		return v, nil
	}
	if len(v.References) > 0 {
		if err := s.validateReferences(ctx, v.References); err != nil {
			return v, err
		}
	}
	now := s.now()
	v.Status = domain.StatusPublished
	v.PublishedAt = &now
	if err := s.repo.UpdateVersion(ctx, schema.ID, v); err != nil {
		return v, err
	}
	return v, nil
}
func (s *Service) Deprecate(ctx context.Context, ns, name string, n int) (domain.SchemaVersion, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return domain.SchemaVersion{}, err
	}
	v, err := s.repo.GetVersion(ctx, schema.ID, n)
	if err != nil {
		return v, err
	}
	v.Status = domain.StatusDeprecated
	return v, s.repo.UpdateVersion(ctx, schema.ID, v)
}
func (s *Service) validateReferences(ctx context.Context, refs []domain.Reference) error {
	for _, r := range refs {
		schema, err := s.repo.GetSchema(ctx, r.Namespace, r.Name)
		if err != nil {
			return fmt.Errorf("reference %s.%s: %w", r.Namespace, r.Name, err)
		}
		if _, err := s.repo.GetVersion(ctx, schema.ID, r.Version); err != nil {
			return fmt.Errorf("reference %s.%s v%d: %w", r.Namespace, r.Name, r.Version, err)
		}
	}
	return nil
}
func (s *Service) CheckCompatibility(ctx context.Context, ns, name string, n int, newDef string) (domain.CompatibilityResult, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return domain.CompatibilityResult{}, err
	}
	old, err := s.repo.GetVersion(ctx, schema.ID, n)
	if err != nil {
		return domain.CompatibilityResult{}, err
	}
	return s.cmp.Compare(ctx, schema.Type, old.Definition, newDef, schema.Compatibility)
}
func (s *Service) Validate(ctx context.Context, ns, name string, n int, payload map[string]any) (domain.ValidationResult, error) {
	schema, err := s.repo.GetSchema(ctx, ns, name)
	if err != nil {
		return domain.ValidationResult{}, err
	}
	v, err := s.repo.GetVersion(ctx, schema.ID, n)
	if err != nil {
		return domain.ValidationResult{}, err
	}
	r, err := s.cmp.Validate(ctx, schema.Type, v.Definition, payload)
	r.CheckedAt = s.now()
	return r, err
}
func decodeDefinition(raw string) (map[string]any, error) {
	var out map[string]any
	err := json.Unmarshal([]byte(raw), &out)
	return out, err
}
func newID(prefix string) string { return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()) }
