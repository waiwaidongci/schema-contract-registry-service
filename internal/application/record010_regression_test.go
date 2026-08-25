package application

import (
	"context"
	"errors"
	"testing"

	"github.com/example/schema-registry-service/internal/domain"
)

type record010Repository struct {
	schemas    []domain.Schema
	version    domain.SchemaVersion
	listCtxErr error
}

func (r *record010Repository) CreateNamespace(context.Context, domain.Namespace) error { return nil }
func (r *record010Repository) GetNamespace(context.Context, string) (domain.Namespace, error) {
	return domain.Namespace{Name: "core"}, nil
}
func (r *record010Repository) ListNamespaces(ctx context.Context) ([]domain.Namespace, error) {
	r.listCtxErr = ctx.Err()
	return []domain.Namespace{{Name: "core"}}, ctx.Err()
}
func (r *record010Repository) CreateSchema(context.Context, domain.Schema) error { return nil }
func (r *record010Repository) GetSchema(context.Context, string, string) (domain.Schema, error) {
	return domain.Schema{ID: "schema-1", Namespace: "core", Name: "entry", Type: domain.TypeJSON, Compatibility: domain.CompatBackward}, nil
}
func (r *record010Repository) ListSchemas(context.Context, string) ([]domain.Schema, error) {
	return r.schemas, nil
}
func (r *record010Repository) CreateVersion(context.Context, string, domain.SchemaVersion) error {
	return nil
}
func (r *record010Repository) GetVersion(context.Context, string, int) (domain.SchemaVersion, error) {
	return r.version, nil
}
func (r *record010Repository) ListVersions(context.Context, string) ([]domain.SchemaVersion, error) {
	return []domain.SchemaVersion{r.version}, nil
}
func (r *record010Repository) UpdateVersion(context.Context, string, domain.SchemaVersion) error {
	return nil
}

type cancelAfterFirstComparator struct {
	cancel context.CancelFunc
	calls  int
}

func (c *cancelAfterFirstComparator) Compare(context.Context, domain.SchemaType, string, string, domain.Compatibility) (domain.CompatibilityResult, error) {
	return domain.CompatibilityResult{}, nil
}
func (c *cancelAfterFirstComparator) Validate(ctx context.Context, _ domain.SchemaType, _ string, _ map[string]any) (domain.ValidationResult, error) {
	c.calls++
	if c.calls == 1 {
		c.cancel()
	}
	return domain.ValidationResult{Valid: true}, nil
}

func TestBatchValidationStopsAtCancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	comparator := &cancelAfterFirstComparator{cancel: cancel}
	repo := &record010Repository{version: domain.SchemaVersion{Version: 1, Definition: `{}`, Status: domain.StatusPublished}}
	service := NewService(repo, repo, comparator)
	items := []BatchValidation{{Version: 1}, {Version: 1}, {Version: 1}}
	results, err := service.ValidateBatch(ctx, "core", "entry", items)
	if !errors.Is(err, context.Canceled) || len(results) != 1 || comparator.calls != 1 {
		t.Fatalf("results=%v err=%v calls=%d", results, err, comparator.calls)
	}
}

func TestSearchResultsDoNotAliasRepositoryData(t *testing.T) {
	repo := &record010Repository{schemas: []domain.Schema{{Name: "alpha"}, {Name: "beta"}, {Name: "gamma"}}}
	service := NewService(repo, repo, domain.JSONComparator{})
	result, err := service.Search(context.Background(), Query{Name: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Schemas) != 1 || result.Schemas[0].Name != "beta" {
		t.Fatalf("search result=%+v", result)
	}
	if repo.schemas[0].Name != "alpha" || repo.schemas[1].Name != "beta" {
		t.Fatalf("search compacted repository storage: %+v", repo.schemas)
	}
}

func TestReferencesReturnDeepSnapshot(t *testing.T) {
	repo := &record010Repository{version: domain.SchemaVersion{Version: 1, References: []domain.Reference{{Name: "base"}}}}
	service := NewService(repo, repo, domain.JSONComparator{})
	first, err := service.References(context.Background(), ReferenceQuery{Namespace: "core", Name: "entry", Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	first[0].Name = "caller"
	second, _ := service.References(context.Background(), ReferenceQuery{Namespace: "core", Name: "entry", Version: 1})
	if second[0].Name != "base" {
		t.Fatalf("reference snapshot changed source: %+v", second)
	}
}

func TestCommandQueriesPreserveContextErrors(t *testing.T) {
	repo := &record010Repository{}
	service := NewService(repo, repo, domain.JSONComparator{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.HandleListNamespaces(ctx, ListNamespaceQuery{})
	if !errors.Is(err, context.Canceled) || !errors.Is(repo.listCtxErr, context.Canceled) {
		t.Fatalf("command error=%v repository context=%v", err, repo.listCtxErr)
	}
}
