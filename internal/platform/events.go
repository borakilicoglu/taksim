package platform

import (
	"sync"
	"time"
)

type Event struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Source     string         `json:"source"`
	OccurredAt string         `json:"occurred_at"`
	Payload    map[string]any `json:"payload"`
}

type EventBus struct {
	mu     sync.Mutex
	events []Event
}

func NewEventBus() *EventBus {
	return &EventBus{events: []Event{}}
}

func (b *EventBus) Publish(eventType string, source string, payload map[string]any) Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	event := Event{
		ID:         NewID("evt"),
		Type:       eventType,
		Source:     source,
		OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:    cloneMap(payload),
	}
	b.events = append(b.events, event)
	Log("info", "event published", LogFields{"event_id": event.ID, "event_type": event.Type, "source": source})
	return event
}

func (b *EventBus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	events := make([]Event, len(b.events))
	copy(events, b.events)
	return events
}

var Events = NewEventBus()
