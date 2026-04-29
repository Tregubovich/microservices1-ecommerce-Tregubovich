package stocks

import (
	"context"

	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/sqlc"
)

type postgresStocksRepository struct {
	queries *sqlc.Queries
}

func NewPostgresStocksRepository(db sqlc.DBTX) *postgresStocksRepository {
	return &postgresStocksRepository{
		queries: sqlc.New(db),
	}
}

func (p *postgresStocksRepository) Get(ctx context.Context, sku uint32) (uint64, error) {
	count, err := p.queries.Get(ctx, int32(sku))
	if err != nil {
		return 0, err
	}
	return uint64(count), nil
}

func (p *postgresStocksRepository) Set(ctx context.Context, sku uint32, count uint64) error {
	err := p.queries.Set(ctx, sqlc.SetParams{
		Sku:   int32(sku),
		Count: int64(count),
	})
	return err
}

func (p *postgresStocksRepository) Reserve(ctx context.Context, sku uint32, count uint32) error {
	_, err := p.queries.Reserve(ctx, sqlc.ReserveParams{
		Sku:   int32(sku),
		Count: int64(count),
	})
	return err
}

func (p *postgresStocksRepository) Release(ctx context.Context, sku uint32, count uint32) error {
	_, err := p.queries.Release(ctx, sqlc.ReleaseParams{
		Sku:   int32(sku),
		Count: int64(count),
	})
	return err
}
