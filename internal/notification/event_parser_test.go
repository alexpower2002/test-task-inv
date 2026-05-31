package notification

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser_ParseEvent(t *testing.T) {
	parser := NewEventParser()
	tests := []struct {
		name      string
		data      []byte
		wantErr   bool
		wantEvent *Event
	}{
		{
			name:    "valid_event",
			data:    []byte(`{"event_id":"uuid-123","user_id":12345,"event_type":"order_created","timestamp":"2024-01-01T00:00:00Z","payload":{"key":"value"}}`),
			wantErr: false,
		},
		{
			name:    "valid_event_parses_correct_fields",
			data:    []byte(`{"event_id":"uuid-456","user_id":999,"event_type":"order_shipped","timestamp":"2024-06-15T10:30:00Z","payload":{"order_id":42}}`),
			wantErr: false,
			wantEvent: &Event{
				EventID:   EventID("uuid-456"),
				UserID:    UserID(999),
				EventType: EventTypeOrderShipped,
				Payload:   []byte(`{"order_id":42}`),
			},
		},
		{
			name:    "invalid_json_returns_error",
			data:    []byte(`{invalid}`),
			wantErr: true,
		},
		{
			name:    "empty_json_returns_error",
			data:    []byte(`{}`),
			wantErr: true,
		},
		{
			name:    "unknown_event_type_returns_error",
			data:    []byte(`{"event_id":"1","user_id":1,"event_type":"unknown","timestamp":"2024-01-01T00:00:00Z"}`),
			wantErr: true,
		},
		{
			name:    "empty_event_type_returns_error",
			data:    []byte(`{"event_id":"1","user_id":1,"event_type":"","timestamp":"2024-01-01T00:00:00Z"}`),
			wantErr: true,
		},
		{
			name:    "null_input_returns_error",
			data:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := parser.ParseEvent(tt.data)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.wantEvent != nil {
				assert.Equal(t, tt.wantEvent.EventID, event.EventID)
				assert.Equal(t, tt.wantEvent.UserID, event.UserID)
				assert.Equal(t, tt.wantEvent.EventType, event.EventType)
				assert.Equal(t, tt.wantEvent.Payload, event.Payload)
			}
		})
	}
}
