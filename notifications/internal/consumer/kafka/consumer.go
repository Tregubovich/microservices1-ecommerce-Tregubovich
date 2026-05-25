package kafka

import (
	"context"
	"encoding/json"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	"go.uber.org/zap"
)

const SLEEP = 5 * time.Second

//go:generate mockgen -source=consumer.go -destination=mocks/notitfier_mock.go -package=mocks
type (
	notifier interface {
		Send(ctx context.Context, userID int64, orderID int64, status string) error
	}

	consumer interface {
		Poll(timeoutMs int) ckafka.Event
		SubscribeTopics(topics []string, rebalanceCb ckafka.RebalanceCb) error
		CommitMessage(msg *ckafka.Message) ([]ckafka.TopicPartition, error)
		SeekPartitions(partitions []ckafka.TopicPartition) ([]ckafka.TopicPartition, error)
		Assign(partitions []ckafka.TopicPartition) error
		Unassign() error
		Close() error
	}
)

func RunConsumer(ctx context.Context, logger *zap.Logger, cfg *config.Config, consumer consumer, notifier notifier) error {
	logger.Info("kafka config",
		zap.String("brokers", cfg.Kafka.Brokers),
	)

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
				time.Sleep(SLEEP)
				continue
			}

			if _, err := consumer.CommitMessage(e); err != nil {
				logger.Error("kafka commit",
					zap.Error(err),
					zap.Int32("partition", e.TopicPartition.Partition),
					zap.Int64("offset", int64(e.TopicPartition.Offset)),
				)
				time.Sleep(SLEEP)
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

			time.Sleep(SLEEP)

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
