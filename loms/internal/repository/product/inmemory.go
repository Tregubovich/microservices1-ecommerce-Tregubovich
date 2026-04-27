package product

import (
	"context"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

type inMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[int]*entity.Product
	total    int
}

func NewInMemoryProductRepository() *inMemoryProductRepository {
	return &inMemoryProductRepository{
		products: make(map[int]*entity.Product),
		total:    0,
	}
}

func (i *inMemoryProductRepository) Create(_ context.Context, product *entity.Product) (int, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.total++
	i.products[i.total] = product
	return i.total - 1, nil
}

func (i *inMemoryProductRepository) Get(_ context.Context, sku int) (*entity.Product, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	_, ok := i.products[sku]
	if !ok {
		return nil, xerrors.ErrProductNotFound
	}
	return i.products[sku], nil
}
