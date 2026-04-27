package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mock.go -package=mocks
type (
	CartService interface {
		AddItem(ctx context.Context, userId int64, sku uint32, count uint32) error
		CheckoutCart(ctx context.Context, userId int64) (int64, error)
		ClearCart(ctx context.Context, userId int64) error
		DeleteItem(ctx context.Context, userId int64, sku uint32) error
		ListCart(ctx context.Context, userId int64) ([]*entity.Item, error)
	}
)

type cartServer struct {
	cartService CartService
}

func NewCartServer(
	cartService CartService,
) *cartServer {
	return &cartServer{
		cartService: cartService,
	}
}
