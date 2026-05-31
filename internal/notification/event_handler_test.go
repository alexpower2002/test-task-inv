package notification

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type mockSender struct {
	mockError error
	calls     []Notification
}

func (s *mockSender) Send(_ context.Context, n Notification) error {
	s.calls = append(s.calls, n)
	return s.mockError
}

type stubRuleEngine struct {
	channels []Channel
	err      error
}

func (r *stubRuleEngine) GetChannels(_ EventType) ([]Channel, error) {
	return r.channels, r.err
}

type stubRepo struct {
	tryProcessEventResult bool
	tryProcessEventErr    error
	saveNotificationsErr  error
}

func (r *stubRepo) TryProcessEvent(_ context.Context, _ EventID, _ UserID, _ EventType) (bool, error) {
	return r.tryProcessEventResult, r.tryProcessEventErr
}

func (r *stubRepo) SaveNotifications(_ context.Context, _ []Notification) error {
	return r.saveNotificationsErr
}

func TestEventHandler_HandleEvent(t *testing.T) {
	baseEvent := Event{
		EventID:   EventID("test-event-uuid"),
		UserID:    UserID(12345),
		EventType: EventTypeOrderCreated,
	}

	tests := []struct {
		name     string
		event    Event
		rule     *stubRuleEngine
		sender   *mockSender
		repo     *stubRepo
		wantErr  bool
		wantCall []Channel
	}{
		{
			name:     "order_created_sends_email_and_push",
			event:    baseEvent,
			rule:     &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:   &mockSender{},
			repo:     &stubRepo{tryProcessEventResult: true},
			wantErr:  false,
			wantCall: []Channel{ChannelEmail, ChannelPush},
		},
		{
			name: "payment_received_sends_email_only",
			event: Event{
				EventID:   EventID("test-event-uuid"),
				UserID:    UserID(12345),
				EventType: EventTypePaymentReceived,
			},
			rule:     &stubRuleEngine{channels: []Channel{ChannelEmail}},
			sender:   &mockSender{},
			repo:     &stubRepo{tryProcessEventResult: true},
			wantErr:  false,
			wantCall: []Channel{ChannelEmail},
		},
		{
			name: "order_shipped_sends_push_and_sms",
			event: Event{
				EventID:   EventID("test-event-uuid"),
				UserID:    UserID(12345),
				EventType: EventTypeOrderShipped,
			},
			rule:     &stubRuleEngine{channels: []Channel{ChannelPush, ChannelSMS}},
			sender:   &mockSender{},
			repo:     &stubRepo{tryProcessEventResult: true},
			wantErr:  false,
			wantCall: []Channel{ChannelPush, ChannelSMS},
		},
		{
			name:    "already_processed_skips",
			event:   baseEvent,
			rule:    &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:  &mockSender{},
			repo:    &stubRepo{tryProcessEventResult: false},
			wantErr: false,
		},
		{
			name:    "unknown_event_type_returns_error",
			event:   baseEvent,
			rule:    &stubRuleEngine{err: errors.New("unknown event type")},
			sender:  &mockSender{},
			repo:    &stubRepo{tryProcessEventResult: true},
			wantErr: true,
		},
		{
			name:     "permanent_sender_failure",
			event:    baseEvent,
			rule:     &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:   &mockSender{mockError: errors.New("permanent: provider rejected")},
			repo:     &stubRepo{tryProcessEventResult: true},
			wantErr:  true,
			wantCall: []Channel{ChannelEmail},
		},
		{
			name:     "transient_sender_failure",
			event:    baseEvent,
			rule:     &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:   &mockSender{mockError: errors.New("transient: timeout")},
			repo:     &stubRepo{tryProcessEventResult: true},
			wantErr:  true,
			wantCall: []Channel{ChannelEmail},
		},
		{
			name:    "try_process_repo_error",
			event:   baseEvent,
			rule:    &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:  &mockSender{},
			repo:    &stubRepo{tryProcessEventErr: errors.New("db_error")},
			wantErr: true,
		},
		{
			name:     "save_notifications_repo_error",
			event:    baseEvent,
			rule:     &stubRuleEngine{channels: []Channel{ChannelEmail, ChannelPush}},
			sender:   &mockSender{},
			repo:     &stubRepo{tryProcessEventResult: true, saveNotificationsErr: errors.New("save_error")},
			wantErr:  true,
			wantCall: []Channel{ChannelEmail, ChannelPush},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewEventHandler(tt.rule, tt.sender, tt.repo)
			err := p.HandleEvent(context.Background(), tt.event)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			if len(tt.wantCall) > 0 {
				got := make([]Channel, len(tt.sender.calls))
				for i, n := range tt.sender.calls {
					got[i] = n.Channel
				}
				require.Equal(t, tt.wantCall, got)
			} else {
				require.Empty(t, tt.sender.calls)
			}
		})
	}
}
