package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mock.go -package=mocks
type (
	ItemService interface {
		AddItem(ctx context.Context, userID int64, sku uint32, count uint32) error
		DeleteItem(ctx context.Context, userID int64, sku uint32) error
	}
	Service interface {
		ClearCart(ctx context.Context, userID int64) error
		ListCart(ctx context.Context, userID int64) ([]*entity.Item, error)
		CheckoutCart(ctx context.Context, userID int64) (int64, error)
	}
)

type cartServer struct {
	itemService ItemService
	cartService Service
}

func NewCartServer(
	itemService ItemService,
	cartService Service,
) *cartServer {
	return &cartServer{
		itemService: itemService,
		cartService: cartService,
	}
}
