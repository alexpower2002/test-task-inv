package notification

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

var (
	ErrTransientFailure = errors.New("transient delivery failure")
	ErrPermanentFailure = errors.New("permanent delivery failure")
)

type Sender interface {
	Send(ctx context.Context, notification Notification) error
}

type Notification struct {
	EventID   EventID
	UserID    UserID
	EventType EventType
	Channel   Channel
}

type FaultySender struct {
	inner       Sender
	maxRetries  int
	baseBackoff time.Duration
	rollFn      func() error
}

func NewFaultySender(inner Sender, maxRetries int, baseBackoff time.Duration) Sender {
	return &FaultySender{
		inner:       inner,
		maxRetries:  maxRetries,
		baseBackoff: baseBackoff,
		rollFn:      randomRoll,
	}
}

func randomRoll() error {
	v := rand.Float64()
	switch {
	case v < 0.01:
		return ErrPermanentFailure
	case v < 0.11:
		return ErrTransientFailure
	default:
		return nil
	}
}

func (s *FaultySender) Send(ctx context.Context, notification Notification) error {
	var lastErr error
	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := s.baseBackoff * (1 << (attempt - 1))
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		if err := s.rollFn(); errors.Is(err, ErrPermanentFailure) {
			return err
		} else if err != nil {
			lastErr = err
			continue
		}

		if err := s.inner.Send(ctx, notification); err != nil {
			lastErr = err
			continue
		}

		return nil
	}
	return fmt.Errorf("delivery failed after %d attempt(s): %w", s.maxRetries+1, lastErr)
}
