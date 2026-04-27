package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

// TODO: mocks

type (
	//ItemService interface {
	//
	//}

	CartService interface {
		AddItem(ctx context.Context, userId int, sku int, count int) error
		CheckoutCart(ctx context.Context, userId int) (int, error)
		ClearCart(ctx context.Context, userId int) error
		DeleteItem(ctx context.Context, userId int, sku int) error
		ListCart(ctx context.Context, userId int) ([]*entity.Item, error)
	}
)

type cartServer struct {
	//itemService ItemService
	cartService CartService
}

func NewCartServer(
	//itemService ItemService,
	cartService CartService,
) *cartServer {
	return &cartServer{
		//itemService: itemService,
		cartService: cartService,
	}
}
