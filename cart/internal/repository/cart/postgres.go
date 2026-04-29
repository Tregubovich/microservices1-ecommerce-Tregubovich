package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/sqlc"
)

type postgresCartRepository struct {
	queries *sqlc.Queries
}

func NewPostgresCartRepository(db sqlc.DBTX) *postgresCartRepository {
	return &postgresCartRepository{
		queries: sqlc.New(db),
	}
}

func (p *postgresCartRepository) Add(ctx context.Context, userId int64, item *entity.Item) error {
	err := p.queries.Add(ctx, sqlc.AddParams{
		UserID: userId,
		Sku:    int32(item.Sku),
		Amount: int32(item.Amount),
		Name:   item.Name,
		Price:  int32(item.Price),
	})
	return err
}

func (p *postgresCartRepository) Delete(ctx context.Context, userId int64, sku uint32) error {
	err := p.queries.Delete(ctx, sqlc.DeleteParams{
		UserID: userId,
		Sku:    int32(sku),
	})
	return err
}

func (p *postgresCartRepository) ListItems(ctx context.Context, userId int64) ([]*entity.Item, error) {
	items, err := p.queries.ListItems(ctx, userId)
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
