package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

//go:generate mockgen -source=sqlc/querier.go -destination=mocks/querier.go -package=mocks
type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresOutboxRepository struct {
	db      DB
	queries sqlc.Querier
}

func NewPostgresOutboxRepository(db DB) *postgresOutboxRepository {
	return &postgresOutboxRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (o *postgresOutboxRepository) getQueries(ctx context.Context) sqlc.Querier {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}

	return o.queries
}

func (o *postgresOutboxRepository) SendMessage(
	ctx context.Context,
	idempotencyKey string,
	kind entity.Kind,
	message []byte,
) error {
	err := o.getQueries(ctx).SendOutboxMessage(ctx, sqlc.SendOutboxMessageParams{
		IdempotencyKey: idempotencyKey,
		Data:           message,
		Kind:           int32(kind),
	})

	if err != nil {
		return fmt.Errorf("send outbox message: %w", err)
	}

	return nil
}

func (o *postgresOutboxRepository) GetMessages(ctx context.Context, batchSize int, inProgressTTL time.Duration) ([]entity.Data, error) {
	rows, err := o.getQueries(ctx).GetOutboxMessages(ctx, sqlc.GetOutboxMessagesParams{
		InProgressTtl: pgtype.Interval{
			Microseconds: inProgressTTL.Microseconds(),
			Valid:        true,
		},
		BatchSize: int32(batchSize),
	})

	if err != nil {
		return nil, fmt.Errorf("get outbox messages: %w", err)
	}

	result := make([]entity.Data, 0, len(rows))
	for _, row := range rows {
		result = append(result, entity.Data{
			IdempotencyKey: row.IdempotencyKey,
			Data:           row.Data,
			Kind:           entity.Kind(row.Kind),
		})
	}

	return result, nil
}

func (o *postgresOutboxRepository) MarkAsProcessed(ctx context.Context, idempotencyKeys []string) error {
	if len(idempotencyKeys) == 0 {
		return nil
	}

	err := o.getQueries(ctx).MarkOutboxMessagesAsProcessed(ctx, idempotencyKeys)
	if err != nil {
		return fmt.Errorf("mark outbox messages as processed: %w", err)
	}

	return nil
}

func (o *postgresOutboxRepository) MarkAsRetryable(ctx context.Context, idempotencyKeys []string) error {
	if len(idempotencyKeys) == 0 {
		return nil
	}

	err := o.getQueries(ctx).MarkOutboxMessagesAsRetryable(ctx, idempotencyKeys)
	if err != nil {
		return fmt.Errorf("mark outbox messages as retryable: %w", err)
	}

	return nil
}
