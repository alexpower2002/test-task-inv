package notificationprocessor

import (
	"context"
	"fmt"
	"time"

	"test-task-inv/internal/config"
	"test-task-inv/internal/kafka"
	"test-task-inv/internal/notification"
	"test-task-inv/internal/notification/channel"
	"test-task-inv/internal/storage"
)

type app struct {
	cfg      *config.Config
	consumer *kafka.Consumer
	worker   *notification.Worker
	repo     *storage.PostgresRepository
}

func NewApp(cfg *config.Config) *app {
	return &app{cfg: cfg}
}

func (a *app) Register() error {
	repo, err := storage.NewPostgresRepository(a.cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres repository: %w", err)
	}
	a.repo = repo

	ruleEngine := notification.NewRuleEngine()
	router := channel.NewRouter(map[notification.Channel]notification.Sender{
		notification.ChannelEmail: channel.NewEmailStub(),
		notification.ChannelPush:  channel.NewPushStub(),
		notification.ChannelSMS:   channel.NewSMSStub(),
	})
	sender := notification.NewFaultySender(router, a.cfg.MaxRetries, time.Duration(a.cfg.BaseBackoffMs)*time.Millisecond)
	handler := notification.NewEventHandler(ruleEngine, sender, a.repo)

	a.consumer = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: a.cfg.KafkaBrokers,
		Topic:   a.cfg.KafkaTopic,
		GroupID: a.cfg.KafkaGroupID,
	})
	a.worker = notification.NewWorker(a.consumer, handler, notification.NewEventParser())

	return nil
}

func (a *app) Resolve(ctx context.Context) error {
	return a.worker.Run(ctx)
}

func (a *app) Release() error {
	if err := a.consumer.Close(); err != nil {
		return err
	}
	if err := a.repo.Close(); err != nil {
		return err
	}
	return nil
}
