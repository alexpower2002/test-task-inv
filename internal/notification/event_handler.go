package notification

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"
)

type sender interface {
	Send(ctx context.Context, notification Notification) error
}

type Repository interface {
	TryProcessEvent(ctx context.Context, eventID EventID, userID UserID, eventType EventType) (bool, error)
	SaveNotifications(ctx context.Context, notifications []Notification) error
}

type ruleEngine interface {
	GetChannels(eventType EventType) ([]Channel, error)
}

type EventHandler struct {
	ruleEngine ruleEngine
	sender     sender
	repo       Repository
}

func NewEventHandler(ruleEngine ruleEngine, sender sender, repo Repository) *EventHandler {
	return &EventHandler{
		ruleEngine: ruleEngine,
		sender:     sender,
		repo:       repo,
	}
}

func (h *EventHandler) HandleEvent(ctx context.Context, event Event) error {
	claimed, err := h.repo.TryProcessEvent(ctx, event.EventID, event.UserID, event.EventType)
	if err != nil {
		return fmt.Errorf("try process: %w", err)
	}
	if !claimed {
		log.Info().Str("event_id", string(event.EventID)).Msg("event already processed, skipping")
		return nil
	}

	channels, err := h.ruleEngine.GetChannels(event.EventType)
	if err != nil {
		return fmt.Errorf("get notification channels: %w", err)
	}

	notifications := make([]Notification, 0, len(channels))
	for _, channel := range channels {
		n := Notification{
			EventID:   event.EventID,
			UserID:    event.UserID,
			EventType: event.EventType,
			Channel:   channel,
		}

		if err := h.sender.Send(ctx, n); err != nil {
			return fmt.Errorf("send %s notification: %w", channel, err)
		}

		log.Info().
			Str("event_id", string(event.EventID)).
			Int64("user_id", int64(event.UserID)).
			Str("channel", string(channel)).
			Msg("notification sent")

		notifications = append(notifications, n)
	}

	if err := h.repo.SaveNotifications(ctx, notifications); err != nil {
		return fmt.Errorf("save notifications: %w", err)
	}

	return nil
}
