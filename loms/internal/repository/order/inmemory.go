package order

import (
	"context"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

type inMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[int64]*entity.Order
}

func NewInMemoryOrderRepository() *inMemoryOrderRepository {
	return &inMemoryOrderRepository{
		orders: make(map[int64]*entity.Order),
	}
}

func (i *inMemoryOrderRepository) Create(_ context.Context, order *entity.Order) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, ok := i.orders[order.ID()]; ok {
		return xerrors.ErrOrderAlreadyExists
	}
	i.orders[order.ID()] = order
	return nil
}

func (i *inMemoryOrderRepository) Get(_ context.Context, id int64) (*entity.Order, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	order, ok := i.orders[id]

	if !ok {
		return nil, xerrors.ErrOrderNotFound
	}
	return order, nil
}
