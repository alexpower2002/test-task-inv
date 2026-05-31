package channel

import (
	"context"

	"github.com/rs/zerolog/log"

	"test-task-inv/internal/notification"
)

type SMSStub struct{}

func NewSMSStub() *SMSStub {
	return &SMSStub{}
}

func (s *SMSStub) Send(_ context.Context, n notification.Notification) error {
	if err := randomRoll(); err != nil {
		return err
	}

	log.Info().
		Int64("user_id", int64(n.UserID)).
		Str("channel", string(n.Channel)).
		Str("event_id", string(n.EventID)).
		Msg("sending sms notification")
	return nil
}
