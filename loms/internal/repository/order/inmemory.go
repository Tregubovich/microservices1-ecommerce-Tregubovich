package order

import (
	"context"
	"sync"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

type inMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[int64]*entity.Order

	nextID int64
}

func NewInMemoryOrderRepository() *inMemoryOrderRepository {
	return &inMemoryOrderRepository{
		orders: make(map[int64]*entity.Order),
	}
}

func (i *inMemoryOrderRepository) Create(_ context.Context, userID int64, items []*entity.Item) (*entity.Order, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.nextID++
	curTime := time.Now()
	order := &entity.Order{
		ID:        i.nextID,
		UserID:    userID,
		Status:    entity.StatusAwaitingPayment,
		CreatedAt: curTime,
		UpdatedAt: curTime,
		Items:     items,
	}
	i.orders[order.ID] = order
	return order, nil
}

func (i *inMemoryOrderRepository) Get(_ context.Context, id int64) (*entity.Order, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	order, ok := i.orders[id]

	if !ok {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

func (i *inMemoryOrderRepository) GetForUpdate(ctx context.Context, id int64) (*entity.Order, error) {
	return i.Get(ctx, id)
}

func (i *inMemoryOrderRepository) SetStatus(ctx context.Context, id int64, status entity.OrderStatus) error {
	o, err := i.Get(ctx, id)
	if err != nil {
		return err
	}
	o.Status = status
	o.UpdatedAt = time.Now()
	return nil
}
