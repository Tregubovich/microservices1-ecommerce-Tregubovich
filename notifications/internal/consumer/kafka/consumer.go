package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	"go.uber.org/zap"
)

type notifier interface {
	Send(ctx context.Context, userID int64, orderID int64, status string) error
}

func RunConsumer(ctx context.Context, logger *zap.Logger, cfg *config.Config, notifier notifier) error {
	brokers := cfg.KafkaBrokerAddrs()
	if len(brokers) == 0 {
		return errors.New("empty kafka brokers")
	}

	consumer, err := ckafka.NewConsumer(&ckafka.ConfigMap{
		"bootstrap.servers":        joinBrokers(brokers),
		"group.id":                 cfg.Kafka.ConsumerGroup,
		"auto.offset.reset":        "earliest",
		"enable.auto.commit":       false,
		"enable.auto.offset.store": false,
		"session.timeout.ms":       cfg.Kafka.SessionTimeout,
	})

	if err != nil {
		return err
	}

	defer func() {
		if err := consumer.Close(); err != nil {
			logger.Error("close kafka consumer", zap.Error(err))
		}
	}()

	if err := consumer.SubscribeTopics([]string{cfg.Kafka.Topic}, nil); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			logger.Info("kafka consumer stopped", zap.Error(ctx.Err()))
			return nil
		default:
		}

		ev := consumer.Poll(cfg.Kafka.PollTimeout)
		if ev == nil {
			continue
		}

		switch e := ev.(type) {
		case *ckafka.Message:
			var payload port.CallbackPayload
			if err := json.Unmarshal(e.Value, &payload); err != nil {
				logger.Error("kafka message unmarshal",
					zap.Error(err),
					zap.ByteString("raw", e.Value),
				)

				continue
			}

			if err := notifier.Send(ctx, payload.UserID, payload.OrderID, payload.Status); err != nil {
				logger.Error("notify order status",
					zap.Error(err),
					zap.Int64("user_id", payload.UserID),
					zap.Int64("order_id", payload.OrderID),
					zap.String("status", payload.Status),
				)
				_, _ = consumer.SeekPartitions([]ckafka.TopicPartition{e.TopicPartition})
				time.Sleep(1 * time.Second)
				continue
			}

			if _, err := consumer.CommitMessage(e); err != nil {
				logger.Error("kafka commit",
					zap.Error(err),
					zap.Int32("partition", e.TopicPartition.Partition),
					zap.Int64("offset", int64(e.TopicPartition.Offset)),
				)
				time.Sleep(1 * time.Second)
				continue
			}

			logger.Info("message committed",
				zap.String("topic", *e.TopicPartition.Topic),
				zap.Int32("partition", e.TopicPartition.Partition),
				zap.Int64("offset", int64(e.TopicPartition.Offset)),
			)

		case ckafka.Error:
			logger.Warn("kafka poll error",
				zap.String("code", e.Code().String()),
				zap.Error(e),
			)

			time.Sleep(1 * time.Second)

		case ckafka.AssignedPartitions:
			logger.Info("kafka partitions assigned",
				zap.Any("partitions", e.Partitions),
			)

			if err := consumer.Assign(e.Partitions); err != nil {
				logger.Error("kafka assign partitions", zap.Error(err))
			}

		case ckafka.RevokedPartitions:
			logger.Info("kafka partitions revoked",
				zap.Any("partitions", e.Partitions),
			)

			if err := consumer.Unassign(); err != nil {
				logger.Error("kafka unassign partitions", zap.Error(err))
			}
		default:
		}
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
