-- +goose Up
-- +goose StatementBegin
ALTER TABLE processed_events
    ADD CONSTRAINT chk_processed_events_event_type
    CHECK (event_type IN ('order_created', 'payment_received', 'order_shipped'))
    NOT VALID;

ALTER TABLE notifications
    ADD CONSTRAINT chk_notifications_event_type
    CHECK (event_type IN ('order_created', 'payment_received', 'order_shipped'))
    NOT VALID;

ALTER TABLE notifications
    ADD CONSTRAINT chk_notifications_channel
    CHECK (channel IN ('email', 'push', 'sms'))
    NOT VALID;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE notifications DROP CONSTRAINT IF EXISTS chk_notifications_channel;
ALTER TABLE notifications DROP CONSTRAINT IF EXISTS chk_notifications_event_type;
ALTER TABLE processed_events DROP CONSTRAINT IF EXISTS chk_processed_events_event_type;
-- +goose StatementEnd
