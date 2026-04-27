package cart

import (
	"context"

	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (c *cartServer) ClearCart(ctx context.Context, request *cartv1.ClearCartRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}

	err := c.cartService.ClearCart(ctx, int(request.GetUserId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error: %v", err.Error())
	}
	return &emptypb.Empty{}, nil
}
