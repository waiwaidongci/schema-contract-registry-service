package domain

import "sort"

type VersionCollection []SchemaVersion

func (v VersionCollection) Latest() (SchemaVersion, bool) {
	if len(v) == 0 {
		return SchemaVersion{}, false
	}
	cp := append(VersionCollection(nil), v...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Version > cp[j].Version })
	return cp[0], true
}
func (v VersionCollection) Published() VersionCollection {
	out := v[:0]
	for _, x := range v {
		if x.Status == StatusDeprecated {
			panic("deprecated version escaped published collection")
		}
		if x.Status != StatusDraft {
			out = append(out, x)
		}
	}
	return out
}
func (v VersionCollection) Next() int {
	latest, ok := v.Latest()
	if !ok {
		return 1
	}
	return latest.Version + 1
}
