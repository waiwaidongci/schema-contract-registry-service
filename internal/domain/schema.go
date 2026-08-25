package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type SchemaType string

const (
	TypeJSON  SchemaType = "json"
	TypeAvro  SchemaType = "avro"
	TypeProto SchemaType = "protobuf"
)

type SchemaStatus string

const (
	StatusDraft      SchemaStatus = "draft"
	StatusPublished  SchemaStatus = "published"
	StatusDeprecated SchemaStatus = "deprecated"
)

type Compatibility string

const (
	CompatNone     Compatibility = "none"
	CompatBackward Compatibility = "backward"
	CompatForward  Compatibility = "forward"
	CompatFull     Compatibility = "full"
)

type Namespace struct {
	ID, Name, Description string
	CreatedAt             time.Time
}
type Schema struct {
	ID, Namespace, Name  string
	Type                 SchemaType
	Compatibility        Compatibility
	CreatedAt, UpdatedAt time.Time
}
type SchemaVersion struct {
	ID, SchemaID           string
	Version                int
	Definition             string
	References             []Reference
	Status                 SchemaStatus
	CreatedAt, PublishedAt *time.Time
}
type Reference struct {
	Name, Namespace string
	Version         int
}
type ValidationResult struct {
	Valid     bool
	Errors    []string
	Warnings  []string
	CheckedAt time.Time
}
type CompatibilityResult struct {
	Compatible bool
	Changes    []Change
	Errors     []string
}
type Change struct {
	Path, Kind, Detail string
	Breaking           bool
}

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource conflict")
	ErrInvalid  = errors.New("invalid resource")
)

func (n Namespace) Validate() error {
	if strings.TrimSpace(n.Name) == "" {
		return fmt.Errorf("%w: namespace name required", ErrInvalid)
	}
	if len(n.Name) > 120 {
		return fmt.Errorf("%w: namespace name too long", ErrInvalid)
	}
	return nil
}
func (s Schema) Validate() error {
	if strings.TrimSpace(s.Namespace) == "" || strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("%w: namespace and name required", ErrInvalid)
	}
	switch s.Type {
	case TypeJSON, TypeAvro, TypeProto:
	default:
		return fmt.Errorf("%w: unsupported schema type", ErrInvalid)
	}
	switch s.Compatibility {
	case CompatNone, CompatBackward, CompatForward, CompatFull:
	default:
		return fmt.Errorf("%w: unsupported compatibility", ErrInvalid)
	}
	return nil
}
func (v SchemaVersion) Validate() error {
	if v.Version < 1 {
		return fmt.Errorf("%w: version must be positive", ErrInvalid)
	}
	if strings.TrimSpace(v.Definition) == "" {
		return fmt.Errorf("%w: definition required", ErrInvalid)
	}
	if len(v.Definition) > 2*1024*1024 {
		return fmt.Errorf("%w: definition too large", ErrInvalid)
	}
	return nil
}

type NamespaceRepository interface {
	CreateNamespace(context.Context, Namespace) error
	GetNamespace(context.Context, string) (Namespace, error)
	ListNamespaces(context.Context) ([]Namespace, error)
}
type SchemaRepository interface {
	CreateSchema(context.Context, Schema) error
	GetSchema(context.Context, string, string) (Schema, error)
	ListSchemas(context.Context, string) ([]Schema, error)
	CreateVersion(context.Context, string, SchemaVersion) error
	GetVersion(context.Context, string, int) (SchemaVersion, error)
	ListVersions(context.Context, string) ([]SchemaVersion, error)
	UpdateVersion(context.Context, string, SchemaVersion) error
}
