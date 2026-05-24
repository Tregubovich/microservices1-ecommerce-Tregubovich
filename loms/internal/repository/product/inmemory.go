package product

import (
	"context"
	"errors"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

var (
	ErrSkuAlreadyInUse = errors.New("sku already in use")
	ErrProductNotFound = errors.New("product not found")
)

type inMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[uint32]*entity.Product
}

func NewInMemoryProductRepository() *inMemoryProductRepository {
	return &inMemoryProductRepository{
		products: make(map[uint32]*entity.Product),
	}
}

func (i *inMemoryProductRepository) Create(_ context.Context, product *entity.Product) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, ok := i.products[product.Sku]; ok {
		return ErrSkuAlreadyInUse
	}
	i.products[product.Sku] = product
	return nil
}

func (i *inMemoryProductRepository) Get(_ context.Context, sku uint32) (*entity.Product, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	product, ok := i.products[sku]
	if !ok || sku != product.Sku {
		return nil, ErrProductNotFound
	}
	return product, nil
}
