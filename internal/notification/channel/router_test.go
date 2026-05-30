package channel

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"test-task-inv/internal/notification"
)

type stubChannelSender struct {
	channel notification.Channel
}

func (s *stubChannelSender) Send(_ context.Context, n notification.Notification) error {
	return nil
}

func TestRouter_Send(t *testing.T) {
	tests := []struct {
		name    string
		senders map[notification.Channel]notification.Sender
		channel notification.Channel
		wantErr bool
		wantMsg string
	}{
		{
			name: "known_channel",
			senders: map[notification.Channel]notification.Sender{
				notification.ChannelEmail: &stubChannelSender{channel: notification.ChannelEmail},
			},
			channel: notification.ChannelEmail,
			wantErr: false,
		},
		{
			name:    "unknown_channel",
			senders: map[notification.Channel]notification.Sender{},
			channel: notification.ChannelSMS,
			wantErr: true,
			wantMsg: "no sender registered for channel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(tt.senders)
			err := router.Send(context.Background(), notification.Notification{
				EventID: notification.EventID("test"),
				UserID:  notification.UserID(1),
				Channel: tt.channel,
			})
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantMsg != "" {
					require.Contains(t, err.Error(), tt.wantMsg)
				}
				return
			}
			require.NoError(t, err)
		})
	}
}
