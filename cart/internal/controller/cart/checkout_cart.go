package cart

import (
	"context"
	"errors"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *cartServer) CheckoutCart(ctx context.Context, request *cartv1.CheckoutCartRequest) (*cartv1.CheckoutCartResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validate: %v", err)
	}
	orderId, err := c.cartService.CheckoutCart(ctx, int(request.GetUserId()))
	if err != nil {
		if errors.Is(err, xerrors.ErrInsufficientStock) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal: %v", err.Error())
	}
	return &cartv1.CheckoutCartResponse{OrderId: int64(orderId)}, nil
}
