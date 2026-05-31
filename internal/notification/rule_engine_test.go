package notification

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRuleEngine_GetChannels(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		want      []Channel
		wantErr   bool
	}{
		{
			name:      "order_created_returns_email_and_push",
			eventType: EventTypeOrderCreated,
			want:      []Channel{ChannelEmail, ChannelPush},
		},
		{
			name:      "payment_received_returns_email",
			eventType: EventTypePaymentReceived,
			want:      []Channel{ChannelEmail},
		},
		{
			name:      "order_shipped_returns_push_and_sms",
			eventType: EventTypeOrderShipped,
			want:      []Channel{ChannelPush, ChannelSMS},
		},
		{
			name:      "unknown_event_type_returns_error",
			eventType: EventType("unknown"),
			wantErr:   true,
		},
		{
			name:      "empty_event_type_returns_error",
			eventType: EventType(""),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewRuleEngine()
			channels, err := engine.GetChannels(tt.eventType)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, channels)
		})
	}
}
