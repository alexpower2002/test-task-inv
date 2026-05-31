package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
)

type event struct {
	EventID   string          `json:"event_id"`
	UserID    int             `json:"user_id"`
	EventType string          `json:"event_type"`
	Timestamp string          `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
	Raw       string          `json:"_raw,omitempty"`
}

func main() {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}
	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = "user_events"
	}

	data, err := os.ReadFile("events.json")
	if err != nil {
		log.Fatalf("read events.json: %v", err)
	}

	var events []event
	if err := json.Unmarshal(data, &events); err != nil {
		log.Fatalf("unmarshal events: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conn, err := kafka.DialLeader(ctx, "tcp", broker, topic, 0)
	if err != nil {
		log.Fatalf("dial leader: %v", err)
	}
	defer conn.Close()

	for _, e := range events {
		var raw []byte
		if e.Raw != "" {
			raw = []byte(e.Raw)
		} else {
			raw, err = json.Marshal(e)
			if err != nil {
				log.Fatalf("marshal event: %v", err)
			}
		}

		_, err = conn.WriteMessages(kafka.Message{Value: raw})
		if err != nil {
			log.Fatalf("write message: %v", err)
		}

		if e.Raw != "" {
			fmt.Printf("produced: raw message\n")
		} else {
			fmt.Printf("produced: %s (%s)\n", e.EventID, e.EventType)
		}
	}

	fmt.Println("all events produced successfully")
}
