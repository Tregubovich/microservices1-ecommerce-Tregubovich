package stocks

import (
	"context"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
)

//go:generate mockgen -source=sqlc/querier.go -destination=mocks/querier.go -package=mocks
type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresStocksRepository struct {
	queries sqlc.Querier
	db      DB
}

func NewPostgresStocksRepository(db DB) *postgresStocksRepository {
	return &postgresStocksRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (p *postgresStocksRepository) getQueries(ctx context.Context) sqlc.Querier {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}
	return p.queries
}

func (p *postgresStocksRepository) Get(ctx context.Context, sku uint32) (uint64, error) {
	count, err := p.getQueries(ctx).Get(ctx, int32(sku))
	if err != nil {
		return 0, err
	}
	return uint64(count), nil
}

func (p *postgresStocksRepository) Set(ctx context.Context, sku uint32, amount uint64) error {
	err := p.getQueries(ctx).Set(ctx, sqlc.SetParams{
		Sku:   int32(sku),
		Count: int64(amount),
	})
	return err
}

func (p *postgresStocksRepository) Reserve(ctx context.Context, sku uint32, amount uint32) error {
	rows, err := p.getQueries(ctx).Reserve(ctx, sqlc.ReserveParams{
		Sku:    int32(sku),
		Amount: int64(amount),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return xerrors.ErrInsufficientStock
	}
	return nil
}

func (p *postgresStocksRepository) Release(ctx context.Context, sku uint32, amount uint32) error {
	_, err := p.getQueries(ctx).Release(ctx, sqlc.ReleaseParams{
		Sku:    int32(sku),
		Amount: int64(amount),
	})
	return err
}
