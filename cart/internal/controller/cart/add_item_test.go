package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAddItemSuccess(t *testing.T) {
	server, itemService, _ := setup(t)

	req := &cartv1.AddItemRequest{
		UserId: 1,
		Sku:    10,
		Count:  5,
	}

	itemService.EXPECT().
		AddItem(gomock.Any(), int64(1), uint32(10), uint32(5)).
		Return(nil).
		Times(1)

	resp, err := server.AddItem(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestAddItemProductNotFound(t *testing.T) {
	server, itemService, _ := setup(t)

	req := &cartv1.AddItemRequest{
		UserId: 1,
		Sku:    10,
		Count:  5,
	}

	itemService.EXPECT().
		AddItem(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(item.ErrProductNotFound).
		Times(1)

	resp, err := server.AddItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestAddItemInsufficientStock(t *testing.T) {
	server, itemService, _ := setup(t)

	req := &cartv1.AddItemRequest{
		UserId: 1,
		Sku:    10,
		Count:  5,
	}

	itemService.EXPECT().
		AddItem(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(item.ErrInsufficientStock).
		Times(1)

	resp, err := server.AddItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestAddItemInternalError(t *testing.T) {
	server, itemService, _ := setup(t)

	req := &cartv1.AddItemRequest{
		UserId: 1,
		Sku:    10,
		Count:  5,
	}

	itemService.EXPECT().
		AddItem(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(errors.New("db error")).
		Times(1)

	resp, err := server.AddItem(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}
