package product

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/sqlc"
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

type postgresProductRepository struct {
	queries sqlc.Querier
	db      DB
}

func NewPostgresProductRepository(db DB) *postgresProductRepository {
	return &postgresProductRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (p *postgresProductRepository) getQueries(ctx context.Context) sqlc.Querier {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}
	return p.queries
}

func (p *postgresProductRepository) Create(ctx context.Context, product *entity.Product) error {
	err := p.getQueries(ctx).Create(ctx, sqlc.CreateParams{
		Sku:   int32(product.Sku),
		Name:  product.Name,
		Price: int32(product.Price),
	})
	return err
}

func (p *postgresProductRepository) Get(ctx context.Context, sku uint32) (*entity.Product, error) {
	product, err := p.getQueries(ctx).Get(ctx, int32(sku))
	if err != nil {
		return nil, err
	}
	return &entity.Product{
		Sku:   uint32(product.Sku),
		Name:  product.Name,
		Price: uint32(product.Price),
	}, nil
}
