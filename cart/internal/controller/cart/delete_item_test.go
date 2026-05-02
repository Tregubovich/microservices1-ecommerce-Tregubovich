package cart

import (
	"context"
	"errors"
	"testing"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDeleteItemSuccess(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.DeleteItemRequest{
		UserId: 1,
		Sku:    10,
	}

	service.EXPECT().
		DeleteItem(gomock.Any(), int64(1), uint32(10)).
		Return(nil).
		Times(1)

	resp, err := server.DeleteItem(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestDeleteItemProductNotFound(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.DeleteItemRequest{
		UserId: 1,
		Sku:    10,
	}

	service.EXPECT().
		DeleteItem(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(xerrors.ErrProductNotFound).
		Times(1)

	resp, err := server.DeleteItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestDeleteItemItemNotInCart(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.DeleteItemRequest{
		UserId: 1,
		Sku:    10,
	}

	service.EXPECT().
		DeleteItem(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(xerrors.ErrItemNotInCart).
		Times(1)

	resp, err := server.DeleteItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestDeleteItemInsufficientStock(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.DeleteItemRequest{
		UserId: 1,
		Sku:    10,
	}

	service.EXPECT().
		DeleteItem(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(xerrors.ErrInsufficientStock).
		Times(1)

	resp, err := server.DeleteItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestDeleteItemInternalError(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.DeleteItemRequest{
		UserId: 1,
		Sku:    10,
	}

	service.EXPECT().
		DeleteItem(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(errors.New("db error")).
		Times(1)

	resp, err := server.DeleteItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}
