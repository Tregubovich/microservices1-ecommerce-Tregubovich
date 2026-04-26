package stocks

import (
	"context"
	"sync"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
)

type inMemoryStocksRepository struct {
	mu     sync.RWMutex
	stocks map[int]int
}

func NewInMemoryStocksRepository() *inMemoryStocksRepository {
	return &inMemoryStocksRepository{
		stocks: make(map[int]int),
	}
}

func (i *inMemoryStocksRepository) Get(_ context.Context, sku int) (int, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	count, ok := i.stocks[sku]

	if !ok {
		return 0, xerrors.ErrProductNotFound
	}

	return count, nil
}

func (i *inMemoryStocksRepository) Set(_ context.Context, sku int, count int) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.stocks[sku] = count
	return nil
}

func (i *inMemoryStocksRepository) Reserve(ctx context.Context, sku int, count int) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	amount, ok := i.stocks[sku]
	if !ok {
		return xerrors.ErrProductNotFound
	}
	if amount < count {
		return xerrors.ErrInsufficientStock
	}
	i.stocks[sku] -= count
	return nil
}

func (i *inMemoryStocksRepository) Release(ctx context.Context, sku int, count int) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, ok := i.stocks[sku]; !ok {
		return xerrors.ErrProductNotFound
	}
	i.stocks[sku] += count
	return nil
}
