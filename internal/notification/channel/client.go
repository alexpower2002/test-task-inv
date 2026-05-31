package channel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"test-task-inv/internal/notification"
)

type Client struct {
	inner       Sender
	maxRetries  int
	baseBackoff time.Duration
}

func NewClient(inner Sender, maxRetries int, baseBackoff time.Duration) *Client {
	return &Client{
		inner:       inner,
		maxRetries:  maxRetries,
		baseBackoff: baseBackoff,
	}
}

func (c *Client) Send(ctx context.Context, n notification.Notification) error {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := c.baseBackoff * (1 << (attempt - 1))
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		err := c.inner.Send(ctx, n)
		if errors.Is(err, ErrPermanentFailure) {
			return err
		} else if err != nil {
			lastErr = err
			continue
		}

		return nil
	}
	return fmt.Errorf("delivery failed after %d attempt(s): %w", c.maxRetries+1, lastErr)
}
