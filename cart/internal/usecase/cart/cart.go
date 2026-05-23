package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mock.go -package=mocks
type (
	cartRepository interface {
		Add(ctx context.Context, userID int64, item *entity.Item) error
		Delete(ctx context.Context, userID int64, sku uint32) error
		Clear(ctx context.Context, userID int64) error
		ListItems(ctx context.Context, userID int64) ([]*entity.Item, error)
	}

	lomsClient interface {
		CreateOrder(ctx context.Context, userID int64, items []*port.Item) (int64, error)
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

type cartService struct {
	cartRepository cartRepository
	lomsClient     lomsClient
	transactor     transactor
}

func NewCartService(
	repository cartRepository,
	loms lomsClient,
	transactor transactor,
) *cartService {
	return &cartService{
		cartRepository: repository,
		lomsClient:     loms,
		transactor:     transactor,
	}
}

func (c *cartService) CheckoutCart(ctx context.Context, userID int64) (int64, error) {
	list, err := c.ListCart(ctx, userID)
	if err != nil {
		return 0, err
	}
	newList := port.FromItems(list)
	var orderID int64
	err = c.transactor.WithTx(ctx, func(ctx context.Context) error {
		if err = c.ClearCart(ctx, userID); err != nil {
			return err
		}
		orderID, err = c.lomsClient.CreateOrder(ctx, userID, newList)
		return err
	})
	if err != nil {
		return 0, err
	}
	return orderID, nil
}

func (c *cartService) ClearCart(ctx context.Context, userID int64) error {
	return c.cartRepository.Clear(ctx, userID)
}

func (c *cartService) ListCart(ctx context.Context, userID int64) ([]*entity.Item, error) {
	list, err := c.cartRepository.ListItems(ctx, userID)
	if err != nil {
		return nil, err
	}
	return list, nil
}
