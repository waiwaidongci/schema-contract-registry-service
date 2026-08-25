package domain

import (
	"encoding/json"
	"fmt"
)

type SchemaDocument struct {
	Raw    string
	Object map[string]any
}

func ParseDocument(raw string) (SchemaDocument, error) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return SchemaDocument{}, fmt.Errorf("parse schema: %w", err)
	}
	if len(obj) == 0 {
		return SchemaDocument{}, fmt.Errorf("schema is empty")
	}
	return SchemaDocument{Raw: raw, Object: obj}, nil
}
func (d SchemaDocument) RootType() string { v, _ := d.Object["type"].(string); return v }
func (d SchemaDocument) Properties() map[string]any {
	v, _ := d.Object["properties"].(map[string]any)
	if v == nil {
		return map[string]any{}
	}
	return v
}
func (d SchemaDocument) Required() map[string]bool { return stringSet(d.Object["required"]) }
