package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
)

type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresCartRepository struct {
	queries *sqlc.Queries
	db      DB
}

func NewPostgresCartRepository(db DB) *postgresCartRepository {
	return &postgresCartRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *postgresCartRepository) getQueries(ctx context.Context) *sqlc.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}
	return r.queries
}

func (p *postgresCartRepository) Add(ctx context.Context, userId int64, item *entity.Item) error {
	err := p.getQueries(ctx).Add(ctx, sqlc.AddParams{
		UserID: userId,
		Sku:    int32(item.Sku),
		Amount: int32(item.Amount),
		Name:   item.Name,
		Price:  int32(item.Price),
	})
	return err
}

func (p *postgresCartRepository) Delete(ctx context.Context, userId int64, sku uint32) error {
	err := p.getQueries(ctx).Delete(ctx, sqlc.DeleteParams{
		UserID: userId,
		Sku:    int32(sku),
	})
	return err
}

func (p *postgresCartRepository) ListItems(ctx context.Context, userId int64) ([]*entity.Item, error) {
	items, err := p.getQueries(ctx).ListItems(ctx, userId)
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
