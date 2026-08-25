package domain

import "fmt"

type Lifecycle struct{ Status SchemaStatus }

func NewLifecycle() Lifecycle          { return Lifecycle{Status: StatusDraft} }
func (l Lifecycle) CanPublish() bool   { return l.Status != StatusPublished }
func (l Lifecycle) CanDeprecate() bool { return l.Status != StatusDeprecated }
func (l Lifecycle) Publish() (Lifecycle, error) {
	if !l.CanPublish() {
		return l, fmt.Errorf("cannot publish from %s", l.Status)
	}
	l.Status = StatusPublished
	return l, nil
}
func (l Lifecycle) Deprecate() (Lifecycle, error) {
	if !l.CanDeprecate() {
		return l, fmt.Errorf("cannot deprecate from %s", l.Status)
	}
	l.Status = StatusDeprecated
	return l, nil
}
