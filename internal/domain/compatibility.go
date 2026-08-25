package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

type Comparator interface {
	Compare(context.Context, SchemaType, string, string, Compatibility) (CompatibilityResult, error)
	Validate(context.Context, SchemaType, string, map[string]any) (ValidationResult, error)
}
type JSONComparator struct{}

func (JSONComparator) Compare(ctx context.Context, typ SchemaType, oldDef, newDef string, mode Compatibility) (CompatibilityResult, error) {
	select {
	case <-ctx.Done():
		return CompatibilityResult{}, ctx.Err()
	default:
	}
	if mode == CompatNone {
		return CompatibilityResult{Compatible: true}, nil
	}
	var oldObj, newObj map[string]any
	if err := json.Unmarshal([]byte(oldDef), &oldObj); err != nil {
		return CompatibilityResult{Compatible: false, Errors: []string{fmt.Sprintf("old schema: %v", err)}}, nil
	}
	if err := json.Unmarshal([]byte(newDef), &newObj); err != nil {
		return CompatibilityResult{Compatible: false, Errors: []string{fmt.Sprintf("new schema: %v", err)}}, nil
	}
	changes := compareObjects(oldObj, newObj, "$")
	compatible := true
	for _, c := range changes {
		if c.Breaking {
			compatible = false
		}
	}
	if mode == CompatForward {
		compatible = forwardCompatible(changes)
	}
	if mode == CompatFull {
		compatible = compatible && forwardCompatible(changes)
	}
	return CompatibilityResult{Compatible: compatible, Changes: changes}, nil
}
func compareObjects(oldObj, newObj map[string]any, path string) []Change {
	changes := make([]Change, 0)
	oldProps, _ := oldObj["properties"].(map[string]any)
	newProps, _ := newObj["properties"].(map[string]any)
	oldReq := stringSet(oldObj["required"])
	newReq := stringSet(newObj["required"])
	keys := map[string]bool{}
	for k := range oldProps {
		keys[k] = true
	}
	for k := range newProps {
		keys[k] = true
	}
	for k := range keys {
		op, ook := oldProps[k]
		np, nok := newProps[k]
		p := path + ".properties." + k
		if !ook {
			if newReq[k] {
				changes = append(changes, Change{Path: p, Kind: "field_added", Detail: "new required field", Breaking: true})
			} else {
				changes = append(changes, Change{Path: p, Kind: "field_added", Detail: "optional field added"})
			}
			continue
		}
		if !nok {
			changes = append(changes, Change{Path: p, Kind: "field_removed", Detail: "field removed", Breaking: oldReq[k]})
			continue
		}
		ot, _ := op.(map[string]any)
		nt, _ := np.(map[string]any)
		ots, _ := ot["type"].(string)
		nts, _ := nt["type"].(string)
		if ots != "" && nts != "" && ots != nts {
			changes = append(changes, Change{Path: p, Kind: "type_changed", Detail: ots + " -> " + nts, Breaking: true})
		}
	}
	for k := range oldReq {
		if !newReq[k] {
			changes = append(changes, Change{Path: path + ".required." + k, Kind: "required_relaxed", Detail: "field is no longer required"})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes
}
func stringSet(v any) map[string]bool {
	out := map[string]bool{}
	a, _ := v.([]any)
	for _, x := range a {
		if s, ok := x.(string); ok {
			out[s] = true
		}
	}
	return out
}
func forwardCompatible(ch []Change) bool {
	for _, c := range ch {
		if c.Kind == "field_removed" || c.Kind == "type_changed" {
			return false
		}
	}
	return true
}
func (JSONComparator) Validate(ctx context.Context, typ SchemaType, def string, payload map[string]any) (ValidationResult, error) {
	r := ValidationResult{Valid: true}
	var schema map[string]any
	if err := json.Unmarshal([]byte(def), &schema); err != nil {
		return ValidationResult{Valid: false, Errors: []string{err.Error()}}, nil
	}
	if t, ok := schema["type"].(string); ok && t != "object" {
		r.Warnings = append(r.Warnings, "root schema is not an object")
	}
	props, _ := schema["properties"].(map[string]any)
	req := stringSet(schema["required"])
	for k := range req {
		if _, ok := payload[k]; !ok {
			r.Valid = false
			r.Errors = append(r.Errors, "missing required field: "+k)
		}
	}
	for k, v := range payload {
		p, ok := props[k].(map[string]any)
		if !ok {
			continue
		}
		expected, _ := p["type"].(string)
		if expected != "" && !jsonTypeMatches(expected, v) {
			r.Valid = false
			r.Errors = append(r.Errors, fmt.Sprintf("field %s expected %s", k, expected))
		}
	}
	return r, nil
}
func jsonTypeMatches(expected string, v any) bool {
	switch expected {
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		_, ok := v.(float64)
		return ok
	case "integer":
		n, ok := v.(float64)
		return ok && n == float64(int64(n))
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	default:
		return true
	}
}
