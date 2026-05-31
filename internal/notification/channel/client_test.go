package channel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"test-task-inv/internal/notification"
)

type mockInnerSender struct {
	mockError  error
	callCount int64
}

func (s *mockInnerSender) Send(_ context.Context, _ notification.Notification) error {
	s.callCount++
	return s.mockError
}

func (s *mockInnerSender) CallCount() int64 {
	return s.callCount
}

type callCounter interface {
	CallCount() int64
}

type stubErrorOnceThenSuccess struct {
	mockError error
}

func (s *stubErrorOnceThenSuccess) Send(_ context.Context, _ notification.Notification) error {
	err := s.mockError
	s.mockError = nil
	return err
}

func TestClient_Send(t *testing.T) {
	n := notification.Notification{
		EventID: notification.EventID("test-event"),
		UserID:  notification.UserID(12345),
		Channel: notification.ChannelEmail,
	}

	tests := []struct {
		name          string
		inner         Sender
		maxRetries    int
		baseBackoff   time.Duration
		wantErr       bool
		wantErrIs     error
		wantErrMsg    string
		wantCallCount int64
	}{
		{
			name:        "success_no_retries_needed",
			inner:       &mockInnerSender{},
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
		{
			name:          "transient_failure_exhausts_retries",
			inner:         &mockInnerSender{mockError: ErrTransientFailure},
			maxRetries:    2,
			baseBackoff:   time.Millisecond,
			wantErr:       true,
			wantErrIs:     ErrTransientFailure,
			wantErrMsg:    "delivery failed",
			wantCallCount: 3,
		},
		{
			name:        "permanent_failure_aborts_immediately",
			inner:       &mockInnerSender{mockError: ErrPermanentFailure},
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
			wantErrIs:   ErrPermanentFailure,
		},
		{
			name:        "error_then_success_on_retry",
			inner:       &stubErrorOnceThenSuccess{mockError: ErrTransientFailure},
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
		{
			name:        "zero_max_retries_disables_retry",
			inner:       &mockInnerSender{mockError: ErrTransientFailure},
			maxRetries:  0,
			baseBackoff: time.Millisecond,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				inner:       tt.inner,
				maxRetries:  tt.maxRetries,
				baseBackoff: tt.baseBackoff,
			}

			err := client.Send(context.Background(), n)
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrIs != nil {
					assert.True(t, errors.Is(err, tt.wantErrIs), "expected error to wrap %v", tt.wantErrIs)
				}
				if tt.wantErrMsg != "" {
					assert.Contains(t, err.Error(), tt.wantErrMsg)
				}
			} else {
				require.NoError(t, err)
			}
			if c, ok := tt.inner.(callCounter); ok && tt.wantCallCount > 0 {
				assert.Equal(t, tt.wantCallCount, c.CallCount())
			}
		})
	}
}
