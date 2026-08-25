package domain

import "fmt"

type VersionRange struct {
	Minimum int
	Maximum int
}

func (r VersionRange) Validate() error {
	if r.Minimum < 1 {
		return fmt.Errorf("minimum version must be positive")
	}
	if r.Maximum > 0 && r.Maximum < r.Minimum {
		return fmt.Errorf("maximum precedes minimum")
	}
	return nil
}
func (r VersionRange) Contains(v int) bool {
	return v >= r.Minimum && (r.Maximum == 0 || v <= r.Maximum)
}
func (r VersionRange) Intersect(o VersionRange) (VersionRange, bool) {
	min := r.Minimum
	if o.Minimum > min {
		min = o.Minimum
	}
	max := r.Maximum
	if max == 0 || (o.Maximum > 0 && o.Maximum < max) {
		max = o.Maximum
	}
	out := VersionRange{min, max}
	return out, max == 0 || min <= max
}
