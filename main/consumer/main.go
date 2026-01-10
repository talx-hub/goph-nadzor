package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"time"

	confluent "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"google.golang.org/protobuf/proto"

	"github.com/talx-hub/goph-nadzor/internal/config"
	"github.com/talx-hub/goph-nadzor/internal/constant"
	eventsv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/events"
	"github.com/talx-hub/goph-nadzor/internal/logger"
)

const PollTimeout = 100 * time.Millisecond

func main() {
	log := logger.New().With(slog.String("app-name", "consumer"))

	cfg, err := config.New()
	if err != nil {
		log.Error(nil, "failed to load config", err)
		return
	}
	log.Info(nil, "config loaded", slog.Any("config", cfg))

	c, err := newMessageConsumer(
		string(constant.TopicMessagesCensored),
		cfg.Brokers[0],
		PollTimeout,
	)
	if err != nil {
		log.Error(nil, "failed to create consumer", err)
		return
	}
	defer func() {
		if err := c.Close(); err != nil {
			log.Error(nil, "failed to close consumer", err)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	go func() {
		<-sigChan
		cancel()
	}()

	handleMessageCB := func(raw *confluent.Message) error {
		msg := &eventsv1.SendMessage{}
		err := proto.Unmarshal(raw.Value, msg)
		if err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}
		log.Info(ctx,
			"message received",
			slog.Any("message", msg))
		return nil
	}

	if err = c.Poll(ctx, log, handleMessageCB); err != nil {
		log.Error(ctx, "failed to poll messages", err)
	}
}

type SingleMessageConsumer struct {
	consumerImpl *confluent.Consumer
	pollTimeout  time.Duration
}

func newMessageConsumer(
	topic string,
	broker string,
	pollTimeout time.Duration,
) (*SingleMessageConsumer, error) {
	c, err := confluent.NewConsumer(
		&confluent.ConfigMap{
			"auto.offset.reset":  "earliest",
			"bootstrap.servers":  broker,
			"enable.auto.commit": "true",
			"group.id":           "log-consumer-group",
			"session.timeout.ms": 6000,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka consumer: %w", err)
	}

	topics := []string{topic}
	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("failed to subscribe to topics: %w", err)
	}

	return &SingleMessageConsumer{
		consumerImpl: c,
		pollTimeout:  pollTimeout,
	}, nil
}

func (c *SingleMessageConsumer) Close() error {
	if err := c.consumerImpl.Close(); err != nil {
		return fmt.Errorf("failed to close consumer: %w", err)
	}
	return nil
}

func (c *SingleMessageConsumer) Poll(
	ctx context.Context,
	log *logger.Logger,
	handleMessage func(
		msg *confluent.Message,
	) error,
) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		ev := c.consumerImpl.Poll(int(c.pollTimeout.Milliseconds()))
		if ev == nil {
			log.Debug(ctx, "poll timeout")
			continue
		}

		switch msg := ev.(type) {
		case *confluent.Message:
			if err := handleMessage(msg); err != nil {
				log.Error(ctx,
					"failed to handle message",
					err)
				continue
			}
			if _, err := c.consumerImpl.CommitMessage(msg); err != nil {
				log.Error(ctx,
					"failed to commit message",
					err)
			}
		case *confluent.Error:
			log.WarnContext(ctx,
				"consumer error",
				slog.Int("code", int(msg.Code())),
				slog.Any("error", msg))
		default:
			log.WarnContext(ctx,
				"unknown consumer event",
				slog.Any("event", ev))
		}
	}
}
