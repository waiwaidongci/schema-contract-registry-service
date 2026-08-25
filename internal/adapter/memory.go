package adapter

import (
	"context"
	"fmt"
	"github.com/example/schema-registry-service/internal/domain"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu         sync.RWMutex
	namespaces map[string]domain.Namespace
	schemas    map[string]domain.Schema
	versions   map[string]map[int]domain.SchemaVersion
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{namespaces: map[string]domain.Namespace{}, schemas: map[string]domain.Schema{}, versions: map[string]map[int]domain.SchemaVersion{}}
}
func (r *MemoryRepository) CreateNamespace(ctx context.Context, n domain.Namespace) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.namespaces[n.Name]; ok {
		return fmt.Errorf("%w: namespace %s", domain.ErrConflict, n.Name)
	}
	r.namespaces[n.Name] = n
	return nil
}
func (r *MemoryRepository) GetNamespace(ctx context.Context, name string) (domain.Namespace, error) {
	select {
	case <-ctx.Done():
		return domain.Namespace{}, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.namespaces[name]
	if !ok {
		return domain.Namespace{}, domain.ErrNotFound
	}
	return n, nil
}
func (r *MemoryRepository) ListNamespaces(ctx context.Context) ([]domain.Namespace, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Namespace, 0, len(r.namespaces))
	for _, n := range r.namespaces {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func schemaKey(ns, name string) string { return ns + ":" + name }
func (r *MemoryRepository) CreateSchema(ctx context.Context, s domain.Schema) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	k := schemaKey(s.Namespace, s.Name)
	if _, ok := r.schemas[k]; ok {
		return fmt.Errorf("%w: schema %s", domain.ErrConflict, k)
	}
	r.schemas[k] = s
	r.versions[k] = map[int]domain.SchemaVersion{}
	return nil
}
func (r *MemoryRepository) GetSchema(ctx context.Context, ns, name string) (domain.Schema, error) {
	select {
	case <-ctx.Done():
		return domain.Schema{}, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.schemas[schemaKey(ns, name)]
	if !ok {
		return domain.Schema{}, domain.ErrNotFound
	}
	return s, nil
}
func (r *MemoryRepository) ListSchemas(ctx context.Context, ns string) ([]domain.Schema, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Schema{}
	for _, s := range r.schemas {
		if ns == "" || s.Namespace == ns {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (r *MemoryRepository) CreateVersion(ctx context.Context, id string, v domain.SchemaVersion) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.schemasByID(id); !ok {
		return domain.ErrNotFound
	}
	key, ok := r.keyByID(id)
	if !ok {
		return domain.ErrNotFound
	}
	if _, ok := r.versions[key][v.Version]; ok {
		return fmt.Errorf("%w: version %d", domain.ErrConflict, v.Version)
	}
	r.versions[key][v.Version] = v
	return nil
}
func (r *MemoryRepository) schemasByID(id string) (domain.Schema, bool) {
	for _, s := range r.schemas {
		if s.ID == id {
			return s, true
		}
	}
	return domain.Schema{}, false
}
func (r *MemoryRepository) keyByID(id string) (string, bool) {
	for k, s := range r.schemas {
		if s.ID == id {
			return k, true
		}
	}
	return "", false
}
func (r *MemoryRepository) GetVersion(ctx context.Context, id string, n int) (domain.SchemaVersion, error) {
	select {
	case <-ctx.Done():
		return domain.SchemaVersion{}, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	key, ok := r.keyByID(id)
	if !ok {
		return domain.SchemaVersion{}, domain.ErrNotFound
	}
	m, ok := r.versions[key]
	if !ok {
		return domain.SchemaVersion{}, domain.ErrNotFound
	}
	v, ok := m[n]
	if !ok {
		return domain.SchemaVersion{}, domain.ErrNotFound
	}
	return v, nil
}
func (r *MemoryRepository) ListVersions(ctx context.Context, id string) ([]domain.SchemaVersion, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	key, ok := r.keyByID(id)
	if !ok {
		return nil, domain.ErrNotFound
	}
	m, ok := r.versions[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	out := make([]domain.SchemaVersion, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}
func (r *MemoryRepository) UpdateVersion(ctx context.Context, id string, v domain.SchemaVersion) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key, ok := r.keyByID(id)
	if !ok {
		return domain.ErrNotFound
	}
	if _, ok := r.versions[key]; !ok {
		return domain.ErrNotFound
	}
	if _, ok := r.versions[key][v.Version]; !ok {
		return domain.ErrNotFound
	}
	r.versions[key][v.Version] = v
	return nil
}
func (r *MemoryRepository) FindSchemaByID(ctx context.Context, id string) (domain.Schema, error) {
	select {
	case <-ctx.Done():
		return domain.Schema{}, ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.schemasByID(id)
	if !ok {
		return domain.Schema{}, domain.ErrNotFound
	}
	return s, nil
}
func (r *MemoryRepository) FindSchemaKey(ctx context.Context, ns, name string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	k := schemaKey(ns, name)
	if _, ok := r.schemas[k]; !ok {
		return "", domain.ErrNotFound
	}
	return k, nil
}

var _ domain.NamespaceRepository = (*MemoryRepository)(nil)
var _ domain.SchemaRepository = (*MemoryRepository)(nil)
