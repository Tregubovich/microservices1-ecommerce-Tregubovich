package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	mock "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/kafka/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func setupConsumer(t *testing.T) (*mock.Mockconsumer, *mock.Mocknotifier, *config.Config) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	consumer := mock.NewMockconsumer(ctrl)
	notifier := mock.NewMocknotifier(ctrl)

	cfg := &config.Config{}
	cfg.Kafka.Topic = "topic"
	cfg.Kafka.PollTimeout = 1

	return consumer, notifier, cfg
}

func TestRunConsumerSubscribeError(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(errors.New("subscribe error"))

	err := RunConsumer(
		context.Background(),
		zap.NewNop(),
		cfg,
		consumer,
		notifier,
	)

	require.Error(t, err)
	require.Contains(t, err.Error(), "subscribe error")
}

func TestRunConsumerMessageSuccess(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	payload := port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	}

	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	topic := "topic"

	msg := &ckafka.Message{
		Value: raw,
		TopicPartition: ckafka.TopicPartition{
			Topic:     &topic,
			Partition: 1,
			Offset:    10,
		},
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(msg).
		AnyTimes()

	notifier.EXPECT().
		Send(gomock.Any(), int64(1), int64(2), "paid").
		Return(nil).
		AnyTimes()

	consumer.EXPECT().
		CommitMessage(msg).
		Return(nil, nil).
		AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err = RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerInvalidJSON(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	msg := &ckafka.Message{
		Value: []byte("invalid-json"),
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(msg).
		AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerNotifierError(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	payload := port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	}

	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	msg := &ckafka.Message{
		Value: raw,
		TopicPartition: ckafka.TopicPartition{
			Partition: 1,
			Offset:    10,
		},
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(msg)

	notifier.EXPECT().
		Send(gomock.Any(), int64(1), int64(2), "paid").
		Return(errors.New("send error"))

	consumer.EXPECT().
		SeekPartitions([]ckafka.TopicPartition{msg.TopicPartition}).
		Return(nil, nil)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err = RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerCommitError(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	payload := port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	}

	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	msg := &ckafka.Message{
		Value: raw,
		TopicPartition: ckafka.TopicPartition{
			Partition: 1,
			Offset:    10,
		},
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(msg)

	notifier.EXPECT().
		Send(gomock.Any(), int64(1), int64(2), "paid").
		Return(nil)

	consumer.EXPECT().
		CommitMessage(msg).
		Return(nil, errors.New("commit error"))

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err = RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerAssignedPartitions(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	event := ckafka.AssignedPartitions{
		Partitions: []ckafka.TopicPartition{
			{Partition: 1},
		},
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(event).
		AnyTimes()

	consumer.EXPECT().
		Assign(event.Partitions).
		Return(nil).
		AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerRevokedPartitions(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	event := ckafka.RevokedPartitions{
		Partitions: []ckafka.TopicPartition{
			{Partition: 1},
		},
	}

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(event).
		AnyTimes()

	consumer.EXPECT().
		Unassign().
		Return(nil).
		AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}

func TestRunConsumerPollError(t *testing.T) {
	consumer, notifier, cfg := setupConsumer(t)

	event := ckafka.NewError(
		ckafka.ErrTransport,
		"transport error",
		false,
	)

	consumer.EXPECT().
		Close().
		Return(nil)

	consumer.EXPECT().
		SubscribeTopics([]string{"topic"}, nil).
		Return(nil)

	consumer.EXPECT().
		Poll(gomock.Any()).
		Return(event)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := RunConsumer(ctx, zap.NewNop(), cfg, consumer, notifier)

	require.NoError(t, err)
}
