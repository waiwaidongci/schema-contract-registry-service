package domain

type Field struct {
	Name        string
	Type        string
	Required    bool
	Description string
	Default     any
}

func FieldsFromDocument(d SchemaDocument) []Field {
	props := d.Properties()
	req := d.Required()
	out := make([]Field, 0, len(props))
	for name, raw := range props {
		obj, _ := raw.(map[string]any)
		typ, _ := obj["type"].(string)
		desc, _ := obj["description"].(string)
		out = append(out, Field{Name: name, Type: typ, Required: req[name], Description: desc, Default: obj["default"]})
	}
	return out
}
func (f Field) BreakingAgainst(old Field) bool {
	return f.Type != old.Type || (!old.Required && f.Required)
}
func (f Field) HasDefault() bool { return f.Default != nil }
