package domain

import "time"

type EventType string

const (
	EventVersionCreated    EventType = "schema.version.created"
	EventVersionPublished  EventType = "schema.version.published"
	EventVersionDeprecated EventType = "schema.version.deprecated"
)

type Event struct {
	ID          string
	Type        EventType
	AggregateID string
	OccurredAt  time.Time
	Attributes  map[string]any
}

func NewEvent(id string, t EventType, aggregate string, attrs map[string]any) Event {
	return Event{ID: id, Type: t, AggregateID: aggregate, OccurredAt: time.Now().UTC(), Attributes: attrs}
}
func (e Event) Valid() bool {
	return e.ID != "" && e.Type != "" && e.AggregateID != "" && !e.OccurredAt.IsZero()
}
