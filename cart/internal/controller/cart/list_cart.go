package cart

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/converter"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *cartServer) ListCart(request *cartv1.ListCartRequest, server cartv1.Cart_ListCartServer) error {
	if err := request.ValidateAll(); err != nil {
		return status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}

	list, err := c.cartService.ListCart(server.Context(), int(request.GetUserId()))
	if err != nil {
		return status.Errorf(codes.Internal, "internal error: %v", err.Error())
	}

	totalPrice := 0
	for _, item := range list {
		totalPrice += item.Price * item.Count
	}
	response := &cartv1.ListCartResponse{
		Items:      converter.FromItems(list),
		TotalPrice: uint32(totalPrice),
	}
	if err := server.Send(response); err != nil {
		return err
	}
	return nil
}
