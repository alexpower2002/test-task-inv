package notification

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockInnerSender struct {
	mockError  error
	callCount int64
}

func (s *mockInnerSender) Send(_ context.Context, _ Notification) error {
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

func (s *stubErrorOnceThenSuccess) Send(_ context.Context, _ Notification) error {
	err := s.mockError
	s.mockError = nil
	return err
}

func alwaysOK() error { return nil }

func TestFaultySender_Send(t *testing.T) {
	notification := Notification{
		EventID: EventID("test-event"),
		UserID:  UserID(12345),
		Channel: ChannelEmail,
	}

	tests := []struct {
		name          string
		inner         Sender
		rollFn        func() error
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
			rollFn:      alwaysOK,
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
		{
			name:        "transient_failure_exhausts_retries",
			inner:       &mockInnerSender{mockError: ErrTransientFailure},
			rollFn:      alwaysOK,
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
			wantErrIs:   ErrTransientFailure,
			wantErrMsg:  "delivery failed",
		},
		{
			name:          "permanent_failure_exhausts_retries",
			inner:         &mockInnerSender{mockError: ErrPermanentFailure},
			rollFn:        alwaysOK,
			maxRetries:    2,
			baseBackoff:   time.Millisecond,
			wantErr:       true,
			wantErrIs:     ErrPermanentFailure,
			wantErrMsg:    "delivery failed",
			wantCallCount: 3,
		},
		{
			name:        "error_then_success_on_retry",
			inner:       &stubErrorOnceThenSuccess{mockError: ErrTransientFailure},
			rollFn:      alwaysOK,
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
		{
			name:        "zero_max_retries_disables_retry",
			inner:       &mockInnerSender{mockError: ErrTransientFailure},
			rollFn:      alwaysOK,
			maxRetries:  0,
			baseBackoff: time.Millisecond,
			wantErr:     true,
		},
		{
			name:        "rollFn_error_triggers_retry",
			inner:       &mockInnerSender{},
			rollFn:      func() error { return ErrTransientFailure },
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
		},
		{
			name:        "rollFn_permanent_aborts_immediately",
			inner:       &mockInnerSender{},
			rollFn:      func() error { return ErrPermanentFailure },
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
			wantErrIs:   ErrPermanentFailure,
		},
		{
			name:          "retries_attempted",
			inner:         &mockInnerSender{mockError: ErrTransientFailure},
			rollFn:        alwaysOK,
			maxRetries:    2,
			baseBackoff:   time.Millisecond,
			wantErr:       true,
			wantCallCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender := &FaultySender{
				inner:       tt.inner,
				rollFn:      tt.rollFn,
				maxRetries:  tt.maxRetries,
				baseBackoff: tt.baseBackoff,
			}

			err := sender.Send(context.Background(), notification)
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
