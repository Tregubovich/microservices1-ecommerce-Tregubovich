package product

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/sqlc"
)

type postgresProductRepository struct {
	queries *sqlc.Queries
}

func NewPostgresProductRepository(db sqlc.DBTX) *postgresProductRepository {
	return &postgresProductRepository{
		queries: sqlc.New(db),
	}
}

func (p *postgresProductRepository) Create(ctx context.Context, product *entity.Product) error {
	err := p.queries.Create(ctx, sqlc.CreateParams{
		Sku:   int32(product.Sku),
		Name:  product.Name,
		Price: int32(product.Price),
	})
	return err
}

func (p *postgresProductRepository) Get(ctx context.Context, sku uint32) (*entity.Product, error) {
	product, err := p.queries.Get(ctx, int32(sku))
	if err != nil {
		return nil, err
	}
	return &entity.Product{
		Sku:   uint32(product.Sku),
		Name:  product.Name,
		Price: uint32(product.Price),
	}, nil
}
