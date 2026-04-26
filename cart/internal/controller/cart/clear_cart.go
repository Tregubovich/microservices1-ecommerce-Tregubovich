package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.tests/cart"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (c cartServer) ClearCart(ctx context.Context, request *cart.ClearCartRequest) (*emptypb.Empty, error) {
	//TODO implement me
	panic("implement me")
}
