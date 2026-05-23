package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
)

//go:generate mockgen -source=sqlc/querier.go -destination=mocks/querier.go -package=mocks
type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresCartRepository struct {
	queries sqlc.Querier
	db      DB
}

func NewPostgresCartRepository(db DB) *postgresCartRepository {
	return &postgresCartRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (p *postgresCartRepository) getQueries(ctx context.Context) sqlc.Querier {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}
	return p.queries
}

func (p *postgresCartRepository) Add(ctx context.Context, userID int64, item *entity.Item) error {
	return p.getQueries(ctx).Add(ctx, sqlc.AddParams{
		UserID: userID,
		Sku:    int32(item.Sku),
		Amount: int32(item.Amount),
		Name:   item.Name,
		Price:  int32(item.Price),
	})
}

func (p *postgresCartRepository) Delete(ctx context.Context, userID int64, sku uint32) error {
	return p.getQueries(ctx).Delete(ctx, sqlc.DeleteParams{
		UserID: userID,
		Sku:    int32(sku),
	})
}

func (p *postgresCartRepository) Clear(ctx context.Context, userID int64) error {
	return p.getQueries(ctx).Clear(ctx, userID)
}

func (p *postgresCartRepository) ListItems(ctx context.Context, userID int64) ([]*entity.Item, error) {
	items, err := p.getQueries(ctx).ListItems(ctx, userID)
	if err != nil {
		return nil, err
	}

	newItems := make([]*entity.Item, len(items))
	for i, item := range items {
		newItems[i] = &entity.Item{
			Sku:    uint32(item.Sku),
			Amount: uint32(item.Amount),
			Name:   item.Name,
			Price:  uint32(item.Price),
		}
	}

	return newItems, nil
}
