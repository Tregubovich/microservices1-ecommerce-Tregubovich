package item

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAddItemSuccess(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return("apple", uint32(1000), nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(100), nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Add(gomock.Any(), int64(1), &entity.Item{
			Sku:    10,
			Amount: 5,
			Name:   "apple",
			Price:  1000,
		}).
		Return(nil).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.NoError(t, err)
}

func TestAddItemProductNotFound(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return("", uint32(0), errors.New("not found")).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, ErrProductNotFound)
}

func TestAddItemStockNotFound(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return("apple", uint32(1000), nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(0), errors.New("not found")).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, ErrProductNotFound)
}

func TestAddItemInsufficientStock(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return("apple", uint32(1000), nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(4), nil).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, ErrInsufficientStock)
}

func TestAddItemRepositoryError(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return("apple", uint32(1000), nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(100), nil).
		Times(1)

	expectedErr := errors.New("db error")

	mocks.cartRepository.EXPECT().
		Add(gomock.Any(), int64(1), gomock.Any()).
		Return(expectedErr).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, expectedErr)
}

func TestDeleteItemSuccess(t *testing.T) {
	service, mocks := setup(t)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
		Return(nil).
		Times(1)

	err := service.DeleteItem(context.Background(), 1, 10)
	require.NoError(t, err)
}

func TestDeleteItemRepositoryError(t *testing.T) {
	service, mocks := setup(t)

	expectedErr := errors.New("db error")

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
		Return(expectedErr).
		Times(1)

	err := service.DeleteItem(context.Background(), 1, 10)
	require.ErrorIs(t, err, expectedErr)
}
