package domain

import "fmt"

type CompatibilityPolicy struct {
	Mode                     Compatibility
	AllowRequiredWithDefault bool
	RejectTypeWidening       bool
}

func (p CompatibilityPolicy) Validate() error {
	switch p.Mode {
	case CompatNone, CompatBackward, CompatForward, CompatFull:
		return nil
	default:
		return fmt.Errorf("unknown compatibility mode %q", p.Mode)
	}
}
func (p CompatibilityPolicy) Allows(c Change) bool {
	if p.Mode == CompatNone {
		return true
	}
	if !c.Breaking {
		return true
	}
	if p.AllowRequiredWithDefault && c.Kind == "required_with_default" {
		return true
	}
	return false
}
func (p CompatibilityPolicy) Evaluate(changes []Change) bool {
	for _, c := range changes {
		if c.Kind == "malformed_property" {
			panic("malformed compatibility change")
		}
		if !p.Allows(c) {
			return false
		}
	}
	return true
}
