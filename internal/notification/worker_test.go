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

type fetchResult struct {
	msg kafka.Message
	err error
}

type callCounter interface {
	CallCount() int64
}

type mockMessageSource struct {
	results []fetchResult
	idx     int64
}

func (s *mockMessageSource) FetchMessage(_ context.Context) (kafka.Message, error) {
	i := int(atomic.AddInt64(&s.idx, 1) - 1)
	if i >= len(s.results) {
		r := s.results[len(s.results)-1]
		return r.msg, r.err
	}
	r := s.results[i]
	return r.msg, r.err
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
	count     int64
	mockError error
}

func (h *mockEventHandler) HandleEvent(_ context.Context, _ Event) error {
	atomic.AddInt64(&h.count, 1)
	return h.mockError
}

func (h *mockEventHandler) CallCount() int64 {
	return atomic.LoadInt64(&h.count)
}

func TestWorker_Run(t *testing.T) {
	msg := func(v string) kafka.Message {
		return kafka.Message{Value: []byte(v)}
	}
	msgEnd := kafka.Message{}

	tests := []struct {
		name          string
		results       []fetchResult
		handler       eventHandler
		wantProcessed int64
	}{
		{
			name: "processes_messages",
			results: []fetchResult{
				{msg: msg(`{"event_id":"1","user_id":1,"event_type":"order_created"}`)},
				{msg: msg(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
				{msg: msgEnd, err: errors.New("end of stream")},
			},
			handler:       &mockEventHandler{},
			wantProcessed: 2,
		},
		{
			name: "poison_pill_skips",
			results: []fetchResult{
				{msg: msg(`invalid json`)},
				{msg: msg(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
				{msg: msgEnd, err: errors.New("end of stream")},
			},
			handler:       &mockEventHandler{},
			wantProcessed: 1,
		},
		{
			name: "processing_failure_continues",
			results: []fetchResult{
				{msg: msg(`{"event_id":"1","user_id":1,"event_type":"order_created"}`)},
				{msg: msg(`{"event_id":"2","user_id":2,"event_type":"payment_received"}`)},
				{msg: msgEnd, err: errors.New("whatever")},
			},
			handler:       &mockEventHandler{mockError: errors.New("processing error")},
			wantProcessed: 2,
		},
		{
			name: "fetch_transient_failure_retries_and_succeeds",
			results: []fetchResult{
				{err: errors.New("kafka broker restarting")},
				{msg: msg(`{"event_id":"1","user_id":1,"event_type":"order_created"}`)},
				{msg: msgEnd, err: errors.New("end of stream")},
			},
			handler:       &mockEventHandler{},
			wantProcessed: 1,
		},
		{
			name: "fetch_persistent_failure_exhausts_retries",
			results: []fetchResult{
				{err: errors.New("kafka broker down")},
			},
			handler:       &mockEventHandler{},
			wantProcessed: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &mockMessageSource{
				results: tt.results,
			}
			worker := NewWorker(source, tt.handler, &stubEventParser{})

			err := worker.Run(context.Background())
			require.Error(t, err)
			if c, ok := tt.handler.(callCounter); ok {
				require.Equal(t, tt.wantProcessed, c.CallCount())
			}
		})
	}
}
