package cart

import (
	"context"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
)

type inMemoryCartRepository struct {
	mu    sync.RWMutex
	carts map[int64]*entity.Cart
}

func NewInMemoryCartRepository() *inMemoryCartRepository {
	return &inMemoryCartRepository{
		carts: make(map[int64]*entity.Cart),
	}
}

func (i *inMemoryCartRepository) Add(_ context.Context, userId int64, item *entity.Item) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, ok := i.carts[userId]; !ok {
		i.carts[userId] = entity.NewCart([]*entity.Item{})
	}
	err := i.carts[userId].AddItem(item)
	if err != nil {
		return err
	}
	return nil
}

func (i *inMemoryCartRepository) Delete(_ context.Context, userId int64, sku uint32) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	cart, ok := i.carts[userId]

	if !ok || !cart.In(sku) {
		return xerrors.ErrItemNotInCart
	}
	cart.RemoveItem(sku)
	return nil
}

func (i *inMemoryCartRepository) ListItems(_ context.Context, userId int64) ([]*entity.Item, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	cart, ok := i.carts[userId]

	if !ok {
		return make([]*entity.Item, 0), nil
	}
	return cart.Items(), nil
}
