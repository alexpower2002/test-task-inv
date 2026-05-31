package notification

import "fmt"

type RuleEngine struct {
	rules map[EventType][]Channel
}

func NewRuleEngine() *RuleEngine {
	return &RuleEngine{
		rules: map[EventType][]Channel{
			EventTypeOrderCreated:   {ChannelEmail, ChannelPush},
			EventTypePaymentReceived: {ChannelEmail},
			EventTypeOrderShipped:   {ChannelPush, ChannelSMS},
		},
	}
}

func (e *RuleEngine) GetChannels(eventType EventType) ([]Channel, error) {
	channels, ok := e.rules[eventType]
	if !ok {
		return nil, fmt.Errorf("unknown event type: %s", eventType)
	}
	return channels, nil
}
