package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/segmentio/kafka-go"
)

type MessageSource interface {
	FetchMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type eventHandler interface {
	HandleEvent(ctx context.Context, event Event) error
}

type eventParser interface {
	ParseEvent(data []byte) (Event, error)
}

type Worker struct {
	source  MessageSource
	handler eventHandler
	parser  eventParser
}

func NewWorker(source MessageSource, handler eventHandler, parser eventParser) *Worker {
	return &Worker{source: source, handler: handler, parser: parser}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		msg, err := w.fetchWithRetry(ctx)
		if err != nil {
			return fmt.Errorf("consumer: %w", err)
		}

		event, err := w.parser.ParseEvent(msg.Value)
		if err != nil {
			log.Warn().Err(err).Bytes("message", msg.Value).Msg("poison pill, committing offset")
			if err := w.source.CommitMessages(ctx, msg); err != nil {
				return fmt.Errorf("commit poison pill offset: %w", err)
			}
			continue
		}

		if err := w.handler.HandleEvent(ctx, event); err != nil {
			log.Error().Err(err).Str("event_id", string(event.EventID)).Msg("processing failed, committing offset")
			if err := w.source.CommitMessages(ctx, msg); err != nil {
				return fmt.Errorf("commit offset after failure: %w", err)
			}
			continue
		}

		if err := w.source.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("commit offset: %w", err)
		}
	}
}

func (w *Worker) fetchWithRetry(ctx context.Context) (kafka.Message, error) {
	const maxRetries = 2
	backoff := 100 * time.Millisecond
	const maxBackoff = 1 * time.Second

	for attempt := 0; ; attempt++ {
		msg, err := w.source.FetchMessage(ctx)
		if err == nil {
			return msg, nil
		}

		if attempt >= maxRetries {
			return kafka.Message{}, err
		}

		log.Warn().Err(err).Int("attempt", attempt+1).Dur("backoff", backoff).Msg("fetch message failed, retrying")

		select {
		case <-ctx.Done():
			return kafka.Message{}, ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
}
