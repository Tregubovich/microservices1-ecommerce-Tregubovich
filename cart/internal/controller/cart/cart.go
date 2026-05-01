package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mock.go -package=mocks
type (
	Service interface {
		AddItem(ctx context.Context, userID int64, sku uint32, count uint32) error
		CheckoutCart(ctx context.Context, userID int64) (int64, error)
		ClearCart(ctx context.Context, userID int64) error
		DeleteItem(ctx context.Context, userID int64, sku uint32) error
		ListCart(ctx context.Context, userID int64) ([]*entity.Item, error)
	}
)

type cartServer struct {
	cartService Service
}

func NewCartServer(
	cartService Service,
) *cartServer {
	return &cartServer{
		cartService: cartService,
	}
}
