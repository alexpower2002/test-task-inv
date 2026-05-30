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
	err       error
	callCount int64
	failUntil int
}

func (s *mockInnerSender) Send(_ context.Context, _ Notification) error {
	s.callCount++
	if s.failUntil > 0 && s.callCount <= int64(s.failUntil) {
		return s.err
	}
	if s.failUntil > 0 {
		return nil
	}
	return s.err
}

func alwaysOK() error { return nil }

func TestFaultySender_Send(t *testing.T) {
	notification := Notification{
		EventID: EventID("test-event"),
		UserID:  UserID(12345),
		Channel: ChannelEmail,
	}

	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name          string
		ctx           context.Context
		inner         *mockInnerSender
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
			inner:       &mockInnerSender{err: ErrTransientFailure},
			rollFn:      alwaysOK,
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
			wantErrIs:   ErrTransientFailure,
			wantErrMsg:  "delivery failed",
		},
		{
			name:        "permanent_failure_exhausts_retries",
			inner:       &mockInnerSender{err: ErrPermanentFailure},
			rollFn:      alwaysOK,
			maxRetries:  2,
			baseBackoff: time.Millisecond,
			wantErr:     true,
			wantErrIs:   ErrPermanentFailure,
			wantErrMsg:  "delivery failed",
		},
		{
			name:        "error_then_success_on_first_retry",
			inner:       &mockInnerSender{err: ErrTransientFailure, failUntil: 1},
			rollFn:      alwaysOK,
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
		{
			name:        "zero_max_retries_disables_retry",
			inner:       &mockInnerSender{err: ErrTransientFailure},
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
			name:        "context_cancellation",
			ctx:         cancelledCtx,
			inner:       &mockInnerSender{err: ErrTransientFailure},
			rollFn:      alwaysOK,
			maxRetries:  3,
			baseBackoff: time.Hour,
			wantErr:     true,
			wantErrIs:   context.Canceled,
		},
		{
			name:          "retries_attempted",
			inner:         &mockInnerSender{err: ErrTransientFailure},
			rollFn:        alwaysOK,
			maxRetries:    2,
			baseBackoff:   time.Millisecond,
			wantErr:       true,
			wantCallCount: 3,
		},
		{
			name:        "fail_then_success",
			inner:       &mockInnerSender{err: ErrPermanentFailure, failUntil: 1},
			rollFn:      alwaysOK,
			maxRetries:  3,
			baseBackoff: time.Millisecond,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.ctx
			if ctx == nil {
				ctx = context.Background()
			}

			sender := &FaultySender{
				inner:       tt.inner,
				rollFn:      tt.rollFn,
				maxRetries:  tt.maxRetries,
				baseBackoff: tt.baseBackoff,
			}

			err := sender.Send(ctx, notification)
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
			if tt.wantCallCount > 0 {
				assert.Equal(t, tt.wantCallCount, tt.inner.callCount)
			}
		})
	}
}
