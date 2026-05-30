package notification

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

type mockMessageSource struct {
	messages []kafka.Message
	idx      int64
}

func (s *mockMessageSource) FetchMessage(ctx context.Context) (kafka.Message, error) {
	i := int(atomic.AddInt64(&s.idx, 1) - 1)
	if i >= len(s.messages) {
		return kafka.Message{}, errors.New("no more messages")
	}
	return s.messages[i], nil
}

func (s *mockMessageSource) CommitMessages(_ context.Context, _ ...kafka.Message) error {
	return nil
}

func (s *mockMessageSource) Close() error {
	return nil
}

type stubEventParser struct{}

func (p *stubEventParser) ParseEvent(data []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(data, &e); err != nil {
		return Event{}, err
	}
	return e, nil
}

type mockEventHandler struct {
	count   int64
	failNum int64
	failErr error
}

func (h *mockEventHandler) HandleEvent(_ context.Context, _ Event) error {
	n := atomic.AddInt64(&h.count, 1)
	if h.failNum > 0 && n == h.failNum {
		return h.failErr
	}
	return nil
}

func TestWorker_Run(t *testing.T) {
	tests := []struct {
		name    string
		messages []kafka.Message
		handler *mockEventHandler
		wantProcessed int64
	}{
		{
			name: "processes_messages",
			messages: []kafka.Message{
				{Value: []byte(`{"event_id":"1","user_id":1,"event_type":"order_created"}`)},
				{Value: []byte(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
			},
			handler: &mockEventHandler{},
			wantProcessed: 2,
		},
		{
			name: "poison_pill_skips",
			messages: []kafka.Message{
				{Value: []byte(`invalid json`)},
				{Value: []byte(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
			},
			handler: &mockEventHandler{},
			wantProcessed: 1,
		},
		{
			name: "processing_failure_continues",
			messages: []kafka.Message{
				{Value: []byte(`{"event_id":"1","user_id":1,"event_type":"order_created"}`)},
				{Value: []byte(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
			},
			handler: &mockEventHandler{failNum: 1, failErr: errors.New("processing error")},
			wantProcessed: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &mockMessageSource{
				messages: tt.messages,
			}
			worker := NewWorker(source, tt.handler, &stubEventParser{})

			err := worker.Run(context.Background())
			require.Error(t, err)
			require.Equal(t, tt.wantProcessed, atomic.LoadInt64(&tt.handler.count))
		})
	}
}
