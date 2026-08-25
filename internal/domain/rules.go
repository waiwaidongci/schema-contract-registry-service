package domain

import (
	"fmt"
	"regexp"
	"strings"
)

type NamingRule struct {
	Pattern   string
	MaxLength int
	Lowercase bool
}

func (r NamingRule) Validate(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.MaxLength > 0 && len(name) > r.MaxLength {
		return fmt.Errorf("name exceeds maximum length")
	}
	if r.Lowercase && name != strings.ToLower(name) {
		return fmt.Errorf("name must be lowercase")
	}
	if r.Pattern != "" {
		ok, e := regexp.MatchString(r.Pattern, name)
		if e != nil {
			return fmt.Errorf("invalid naming rule: %w", e)
		}
		if !ok {
			return fmt.Errorf("name does not match naming rule")
		}
	}
	return nil
}

type ReferenceGraph struct {
	Nodes map[string]GraphNode
	Edges map[string][]string
}
type GraphNode struct {
	Key       string
	Namespace string
	Name      string
	Version   int
}

func NewReferenceGraph() *ReferenceGraph {
	return &ReferenceGraph{Nodes: map[string]GraphNode{}, Edges: map[string][]string{}}
}
func (g *ReferenceGraph) AddNode(n GraphNode) {
	g.Nodes[n.Key] = n
	if _, ok := g.Edges[n.Key]; !ok {
		g.Edges[n.Key] = []string{}
	}
}
func (g *ReferenceGraph) AddEdge(from, to string) { g.Edges[from] = append(g.Edges[from], to) }
func (g *ReferenceGraph) HasCycle() bool {
	visiting := map[string]bool{}
	visited := map[string]bool{}
	var visit func(string) bool
	visit = func(n string) bool {
		if visiting[n] {
			return true
		}
		if visited[n] {
			return false
		}
		visiting[n] = true
		for _, next := range g.Edges[n] {
			if visit(next) {
				return true
			}
		}
		delete(visiting, n)
		visited[n] = true
		return false
	}
	for n := range g.Nodes {
		if visit(n) {
			return true
		}
	}
	return false
}
func (g *ReferenceGraph) Dependencies(key string) []GraphNode {
	out := []GraphNode{}
	for _, d := range g.Edges[key] {
		if n, ok := g.Nodes[d]; ok {
			out = append(out, n)
		}
	}
	return out
}

type VersionPolicy struct {
	Min             int
	Max             int
	AllowDraft      bool
	AllowDeprecated bool
}

func (p VersionPolicy) Accept(v SchemaVersion) bool {
	if v.Version < p.Min {
		return false
	}
	if p.Max > 0 && v.Version > p.Max {
		return false
	}
	if !p.AllowDraft && v.Status == StatusDraft {
		return false
	}
	if !p.AllowDeprecated && v.Status == StatusDeprecated {
		return false
	}
	return true
}

type ChangeSet struct{ Items []Change }

func (c ChangeSet) BreakingCount() int {
	n := 0
	for _, x := range c.Items {
		if x.Breaking {
			n++
		}
	}
	return n
}
func (c ChangeSet) Summary() map[string]int {
	m := map[string]int{}
	for _, x := range c.Items {
		m[x.Kind]++
	}
	return m
}

type PublishRequest struct {
	Namespace string
	Schema    string
	Version   int
	Force     bool
	Actor     string
}

func (p PublishRequest) Validate() error {
	if p.Namespace == "" || p.Schema == "" {
		return ErrInvalid
	}
	if p.Version < 1 {
		return ErrInvalid
	}
	return nil
}

type DeprecationRequest struct {
	Reason string
	Actor  string
}

func (d DeprecationRequest) Normalized() string { return strings.TrimSpace(d.Reason) }

type ValidationOptions struct {
	RejectUnknown bool
	CoerceNumbers bool
	MaxDepth      int
}

func (o ValidationOptions) WithDefaults() ValidationOptions {
	if o.MaxDepth == 0 {
		o.MaxDepth = 32
	}
	return o
}

type RegistryEvent struct {
	ID        string
	Type      string
	Namespace string
	Schema    string
	Version   int
	Actor     string
}

func (e RegistryEvent) Key() string {
	return fmt.Sprintf("%s:%s:%s:%d", e.Type, e.Namespace, e.Schema, e.Version)
}
