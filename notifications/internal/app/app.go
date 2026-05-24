package app

import (
	"context"
	"fmt"
	"os/signal"
	"strings"
	"syscall"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	kafkaconsumer "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/kafka"
	notifier "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	sender := adapter.NewSender(cfg)
	notifier := notifier.NewRestNotifier(cfg, sender)

	if len(cfg.KafkaBrokerAddrs()) == 0 {
		logger.Fatal("no kafka brokers configured (KAFKA_BROKERS)")
		return
	}
	brokers := cfg.KafkaBrokerAddrs()
	consumer, err := ckafka.NewConsumer(&ckafka.ConfigMap{
		"bootstrap.servers":        joinBrokers(brokers),
		"group.id":                 cfg.Kafka.ConsumerGroup,
		"auto.offset.reset":        "earliest",
		"enable.auto.commit":       false,
		"enable.auto.offset.store": false,
		"session.timeout.ms":       cfg.Kafka.SessionTimeout,
	})

	if err != nil {
		logger.Fatal("error creating kafka consumer", zap.Error(err))
		return
	}

	group := errgroup.Group{}
	group.Go(func() error {
		if err := kafkaconsumer.RunConsumer(ctx, logger, cfg, consumer, notifier); err != nil {
			return fmt.Errorf("kafka consumer stopped: %w", err)
		}
		return nil
	})

	<-ctx.Done()
	err = group.Wait()
	if err != nil {
		logger.Error("can't run notification service", zap.Error(err))
	}
}

func joinBrokers(brokers []string) string {
	switch len(brokers) {
	case 0:
		return ""
	case 1:
		return brokers[0]
	}
	return strings.Join(brokers, ",")
}
