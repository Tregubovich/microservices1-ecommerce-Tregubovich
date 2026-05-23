package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestListCartSuccess(t *testing.T) {
	service, mocks := setup(t)

	expected := []*entity.Item{
		{Sku: 10, Amount: 2},
		{Sku: 20, Amount: 1},
	}

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(expected, nil).
		Times(1)

	got, err := service.ListCart(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, expected, got)
}

func TestListCartRepositoryError(t *testing.T) {
	service, mocks := setup(t)

	expectedErr := errors.New("db error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(nil, expectedErr).
		Times(1)

	got, err := service.ListCart(context.Background(), 1)
	require.Nil(t, got)
	require.ErrorIs(t, err, expectedErr)
}

func TestClearCartSuccess(t *testing.T) {
	service, mocks := setup(t)

	mocks.cartRepository.EXPECT().
		Clear(gomock.Any(), int64(1)).
		Return(nil).
		Times(1)

	err := service.ClearCart(context.Background(), 1)
	require.NoError(t, err)
}

func TestClearCartDeleteError(t *testing.T) {
	service, mocks := setup(t)

	expectedErr := errors.New("db error")

	mocks.cartRepository.EXPECT().
		Clear(gomock.Any(), int64(1)).
		Return(expectedErr).
		Times(1)

	err := service.ClearCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
}

func TestCheckoutCartSuccess(t *testing.T) {
	service, mocks := setup(t)

	list := []*entity.Item{
		{Sku: 10, Amount: 2},
		{Sku: 20, Amount: 3},
	}

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.lomsClient.EXPECT().
		CreateOrder(gomock.Any(), int64(1), []*port.Item{
			{Sku: 10, Count: 2},
			{Sku: 20, Count: 3},
		}).
		Return(int64(100), nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Clear(gomock.Any(), int64(1)).
		Return(nil).
		Times(1)

	orderID, err := service.CheckoutCart(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, int64(100), orderID)
}

func TestCheckoutCartListError(t *testing.T) {
	service, mocks := setup(t)

	expectedErr := errors.New("list error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(nil, expectedErr).
		Times(1)

	orderID, err := service.CheckoutCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
	require.Equal(t, int64(0), orderID)
}

func TestCheckoutCartCreateOrderError(t *testing.T) {
	service, mocks := setup(t)

	list := []*entity.Item{
		{Sku: 10, Amount: 2},
	}

	expectedErr := errors.New("loms error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Clear(gomock.Any(), int64(1)).
		Return(nil).
		Times(1)

	mocks.lomsClient.EXPECT().
		CreateOrder(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(int64(0), expectedErr).
		Times(1)

	orderID, err := service.CheckoutCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
	require.Equal(t, int64(0), orderID)
}

func TestCheckoutCartClearCartError(t *testing.T) {
	service, mocks := setup(t)

	list := []*entity.Item{
		{Sku: 10, Amount: 2},
	}

	expectedErr := errors.New("delete error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Clear(gomock.Any(), int64(1)).
		Return(expectedErr).
		Times(1)

	orderID, err := service.CheckoutCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
	require.Equal(t, int64(0), orderID)
}
