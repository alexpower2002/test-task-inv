package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"test-task-inv/internal/notification"
)

func TestBuildBatchInsert(t *testing.T) {
	tests := []struct {
		name          string
		notifications []notification.Notification
		wantQuery     string
		wantArgs      []any
	}{
		{
			name:         "nil_input",
			notifications: nil,
			wantQuery:    "",
			wantArgs:     nil,
		},
		{
			name:         "empty_input",
			notifications: []notification.Notification{},
			wantQuery:    "",
			wantArgs:     nil,
		},
		{
			name: "single_notification",
			notifications: []notification.Notification{
				{
					EventID:   notification.EventID("evt-1"),
					UserID:    notification.UserID(42),
					EventType: notification.EventType("order_created"),
					Channel:   notification.ChannelEmail,
				},
			},
			wantQuery: `INSERT INTO notifications (event_id, user_id, event_type, channel) VALUES ($1, $2, $3, $4) ON CONFLICT (event_id, channel) DO NOTHING`,
			wantArgs:  []any{"evt-1", int64(42), "order_created", "email"},
		},
		{
			name: "multiple_notifications",
			notifications: []notification.Notification{
				{
					EventID:   notification.EventID("evt-1"),
					UserID:    notification.UserID(10),
					EventType: notification.EventType("order_created"),
					Channel:   notification.ChannelEmail,
				},
				{
					EventID:   notification.EventID("evt-1"),
					UserID:    notification.UserID(10),
					EventType: notification.EventType("order_created"),
					Channel:   notification.ChannelPush,
				},
			},
			wantQuery: `INSERT INTO notifications (event_id, user_id, event_type, channel) VALUES ($1, $2, $3, $4), ($5, $6, $7, $8) ON CONFLICT (event_id, channel) DO NOTHING`,
			wantArgs:  []any{"evt-1", int64(10), "order_created", "email", "evt-1", int64(10), "order_created", "push"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args := buildBatchInsert(tt.notifications)
			assert.Equal(t, tt.wantQuery, query)
			assert.Equal(t, tt.wantArgs, args)
		})
	}
}
