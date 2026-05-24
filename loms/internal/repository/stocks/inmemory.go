package stocks

import (
	"context"
	"sync"
)

type inMemoryStocksRepository struct {
	mu     sync.RWMutex
	stocks map[uint32]uint64
}

func NewInMemoryStocksRepository() *inMemoryStocksRepository {
	return &inMemoryStocksRepository{
		stocks: make(map[uint32]uint64),
	}
}

func (i *inMemoryStocksRepository) Get(_ context.Context, sku uint32) (uint64, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	count, ok := i.stocks[sku]

	if !ok {
		return 0, ErrProductNotFound
	}

	return count, nil
}

func (i *inMemoryStocksRepository) Set(_ context.Context, sku uint32, count uint64) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.stocks[sku] = count
	return nil
}

func (i *inMemoryStocksRepository) Reserve(_ context.Context, sku uint32, count uint32) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	amount, ok := i.stocks[sku]
	if !ok {
		return ErrProductNotFound
	}
	if amount < uint64(count) {
		return ErrInsufficientStock
	}
	i.stocks[sku] -= uint64(count)
	return nil
}

func (i *inMemoryStocksRepository) Release(_ context.Context, sku uint32, count uint32) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, ok := i.stocks[sku]; !ok {
		return ErrProductNotFound
	}
	i.stocks[sku] += uint64(count)
	return nil
}
