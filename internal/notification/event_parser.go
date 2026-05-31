package notification

import (
	"encoding/json"
	"fmt"
)

var validEventTypes = map[EventType]bool{
	EventTypeOrderCreated:   true,
	EventTypePaymentReceived: true,
	EventTypeOrderShipped:   true,
}

type EventParser struct{}

func NewEventParser() *EventParser {
	return &EventParser{}
}

func (p *EventParser) ParseEvent(data []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(data, &e); err != nil {
		return Event{}, fmt.Errorf("parse event: %w", err)
	}
	if !validEventTypes[e.EventType] {
		return Event{}, fmt.Errorf("unknown event type: %s", e.EventType)
	}
	return e, nil
}
