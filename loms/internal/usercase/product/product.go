package product

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

//go:generate mockgen -source=product.go -destination=mocks/product_mock.go -package=mocks
type (
	productRepository interface {
		Create(ctx context.Context, product *entity.Product) error
		Get(ctx context.Context, sku uint32) (*entity.Product, error)
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

type productService struct {
	productRepository productRepository
	transactor        transactor

	nextSku uint32
}

func NewProductService(
	productRepository productRepository,
	transactor transactor,
) *productService {
	return &productService{
		productRepository: productRepository,
		transactor:        transactor,
	}
}

func (p *productService) CreateProduct(ctx context.Context, name string, price uint32) (uint32, error) {
	p.nextSku++
	product := &entity.Product{
		Sku:   p.nextSku,
		Name:  name,
		Price: price,
	}
	err := p.transactor.WithTx(ctx, func(ctx context.Context) error {
		if err := p.productRepository.Create(ctx, product); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return product.Sku, nil
}

func (p *productService) GetProduct(ctx context.Context, sku uint32) (*entity.Product, error) {
	product, err := p.productRepository.Get(ctx, sku)
	if err != nil {
		return nil, errors.Join(xerrors.ErrProductNotFound, err)
	}
	return product, nil
}
