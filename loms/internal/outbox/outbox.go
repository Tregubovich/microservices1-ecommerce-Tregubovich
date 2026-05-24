package outbox

import (
	"context"
	"sync"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/config"
	repository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"go.uber.org/zap"
)

type (
	outboxRepository interface {
		GetMessages(ctx context.Context, batchSize int, inProgressTTL time.Duration) ([]repository.Data, error)
		MarkAsProcessed(ctx context.Context, idempotencyKeys []string) error
		MarkAsRetryable(ctx context.Context, idempotencyKeys []string) error
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) (err error)
	}
)

type GlobalHandler = func(kind repository.Kind) (KindHandler, error)
type KindHandler = func(ctx context.Context, data []byte) error

type Outbox interface {
	Start(ctx context.Context, workers int, batchSize int, waitTime time.Duration, inProgressTTL time.Duration)
}

var _ Outbox = (*outboxImpl)(nil)

type outboxImpl struct {
	logger           *zap.Logger
	outboxRepository outboxRepository
	globalHandler    GlobalHandler
	cfg              *config.Config
	transactor       transactor
}

func New(
	logger *zap.Logger,
	outboxRepository outboxRepository,
	globalHandler GlobalHandler,
	cfg *config.Config,
	transactor transactor,
) *outboxImpl {
	return &outboxImpl{
		logger:           logger,
		outboxRepository: outboxRepository,
		globalHandler:    globalHandler,
		cfg:              cfg,
		transactor:       transactor,
	}
}

func (o *outboxImpl) Start(ctx context.Context, workers int, batchSize int, fetchPeriod time.Duration, inProgressTTL time.Duration) {
	wg := sync.WaitGroup{}
	for workerID := 1; workerID <= workers; workerID++ {
		wg.Go(func() {
			o.worker(ctx, batchSize, fetchPeriod, inProgressTTL)
		})
	}
}

func (o *outboxImpl) worker(
	ctx context.Context,
	batchSize int,
	waitTime time.Duration,
	inProgressTTL time.Duration,
) {
	ticker := time.NewTicker(waitTime)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := o.transactor.WithTx(ctx, func(ctx context.Context) error {
				messages, err := o.outboxRepository.GetMessages(ctx, batchSize, inProgressTTL)

				if err != nil {
					return err
				}

				successKeys := make([]string, 0, len(messages)/2)
				failedKeys := make([]string, 0, len(messages)/2)

				for i := 0; i < len(messages); i++ {
					message := messages[i]
					key := message.IdempotencyKey

					var kindHandler KindHandler
					kindHandler, err = o.globalHandler(message.Kind)

					if err != nil {
						continue
					}

					err = kindHandler(ctx, message.Data)

					if err != nil {
						failedKeys = append(failedKeys, key)
						continue
					}

					successKeys = append(successKeys, key)
				}

				err = o.outboxRepository.MarkAsProcessed(ctx, successKeys)

				if err != nil {
					return err
				}

				err = o.outboxRepository.MarkAsRetryable(ctx, failedKeys)

				if err != nil {
					return err
				}

				return nil
			})

			if err != nil {
				o.logger.Error("worker stage error", zap.Error(err))
			}
		}
	}
}
