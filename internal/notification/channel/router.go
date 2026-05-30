package channel

import (
	"context"
	"fmt"

	"test-task-inv/internal/notification"
)

type Router struct {
	senders map[notification.Channel]notification.Sender
}

func NewRouter(senders map[notification.Channel]notification.Sender) *Router {
	return &Router{senders: senders}
}

func (r *Router) Send(ctx context.Context, n notification.Notification) error {
	sender, ok := r.senders[n.Channel]
	if !ok {
		return fmt.Errorf("no sender registered for channel %q", n.Channel)
	}
	return sender.Send(ctx, n)
}
