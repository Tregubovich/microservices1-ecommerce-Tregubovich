package product

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/product"
)

type (
	productRepository interface {
		Create(ctx context.Context, product *entity.Product) (int, error)
		Get(ctx context.Context, sku int) (*entity.Product, error)
	}
)

type productService struct {
	productRepository productRepository
}

func NewProductService(productRepository productRepository) *productService {
	return &productService{
		productRepository: productRepository,
	}
}

func (p *productService) CreateProduct(ctx context.Context, product *entity.Product) (int, error) {
	return p.productRepository.Create(ctx, product)
}

func (p *productService) GetProduct(ctx context.Context, id int) (*entity.Product, error) {
	product, err := p.productRepository.Get(ctx, id)
	if err != nil {
		return nil, xerrors.ErrProductNotFound
	}
	return product, nil
}
