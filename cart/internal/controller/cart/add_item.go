package cart

import (
	"context"
	"errors"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (c *cartServer) AddItem(ctx context.Context, request *cartv1.AddItemRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}

	err := c.cartService.AddItem(ctx, int(request.GetUserId()), int(request.GetSku()), int(request.GetCount()))
	if err != nil {
		if errors.Is(err, xerrors.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		if errors.Is(err, xerrors.ErrInsufficientStock) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err.Error())
	}
	return &emptypb.Empty{}, nil
}
