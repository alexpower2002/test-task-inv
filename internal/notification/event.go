package notification

import (
	"encoding/json"
	"time"
)

type EventID string
type UserID int64
type EventType string
type Channel string

const (
	EventTypeOrderCreated    EventType = "order_created"
	EventTypePaymentReceived EventType = "payment_received"
	EventTypeOrderShipped    EventType = "order_shipped"

	ChannelEmail Channel = "email"
	ChannelPush  Channel = "push"
	ChannelSMS   Channel = "sms"
)

type Event struct {
	EventID   EventID         `json:"event_id"`
	UserID    UserID          `json:"user_id"`
	EventType EventType       `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

type Notification struct {
	EventID   EventID
	UserID    UserID
	EventType EventType
	Channel   Channel
}
