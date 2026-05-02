package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAddItemSuccess(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), &product.GetProductRequest{Sku: 10}).
		Return(&product.GetProductResponse{
			Name:  "iphone",
			Price: 1000,
		}, nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), &stocks.GetStockRequest{Sku: 10}).
		Return(&stocks.GetStockResponse{
			Count: 100,
		}, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Add(gomock.Any(), int64(1), &entity.Item{
			Sku:    10,
			Amount: 5,
			Name:   "iphone",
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
		GetProduct(gomock.Any(), &product.GetProductRequest{Sku: 10}).
		Return(nil, errors.New("not found")).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}

func TestAddItemStockNotFound(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), &product.GetProductRequest{Sku: 10}).
		Return(&product.GetProductResponse{
			Name:  "iphone",
			Price: 1000,
		}, nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), &stocks.GetStockRequest{Sku: 10}).
		Return(nil, errors.New("not found")).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}

func TestAddItemInsufficientStock(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), &product.GetProductRequest{Sku: 10}).
		Return(&product.GetProductResponse{
			Name:  "iphone",
			Price: 1000,
		}, nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), &stocks.GetStockRequest{Sku: 10}).
		Return(&stocks.GetStockResponse{
			Count: 4,
		}, nil).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, xerrors.ErrInsufficientStock)
}

// Этот тест сейчас будет падать, потому что в AddItem игнорируется ошибка cartRepository.Add
func TestAddItemRepositoryError(t *testing.T) {
	service, mocks := setup(t)

	mocks.productClient.EXPECT().
		GetProduct(gomock.Any(), &product.GetProductRequest{Sku: 10}).
		Return(&product.GetProductResponse{
			Name:  "iphone",
			Price: 1000,
		}, nil).
		Times(1)

	mocks.stocksClient.EXPECT().
		GetStock(gomock.Any(), &stocks.GetStockRequest{Sku: 10}).
		Return(&stocks.GetStockResponse{
			Count: 100,
		}, nil).
		Times(1)

	expectedErr := errors.New("db error")

	mocks.cartRepository.EXPECT().
		Add(gomock.Any(), int64(1), gomock.Any()).
		Return(expectedErr).
		Times(1)

	err := service.AddItem(context.Background(), 1, 10, 5)
	require.ErrorIs(t, err, expectedErr)
}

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

func TestClearCartSuccess(t *testing.T) {
	service, mocks := setup(t)

	list := []*entity.Item{
		{Sku: 10, Amount: 2},
		{Sku: 20, Amount: 1},
	}

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(20)).
		Return(nil).
		Times(1)

	err := service.ClearCart(context.Background(), 1)
	require.NoError(t, err)
}

func TestClearCartListError(t *testing.T) {
	service, mocks := setup(t)

	expectedErr := errors.New("list error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(nil, expectedErr).
		Times(1)

	err := service.ClearCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
}

func TestClearCartDeleteError(t *testing.T) {
	service, mocks := setup(t)

	list := []*entity.Item{
		{Sku: 10, Amount: 2},
		{Sku: 20, Amount: 1},
	}

	expectedErr := errors.New("delete error")

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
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
		CreateOrder(gomock.Any(), &loms.CreateOrderRequest{
			UserId: 1,
			Items: []*loms.Item{
				{Sku: 10, Count: 2},
				{Sku: 20, Count: 3},
			},
		}).
		Return(&loms.CreateOrderResponse{
			OrderId: 100,
		}, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(20)).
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

	mocks.lomsClient.EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		Return(nil, expectedErr).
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

	mocks.lomsClient.EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		Return(&loms.CreateOrderResponse{OrderId: 100}, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return(list, nil).
		Times(1)

	mocks.cartRepository.EXPECT().
		Delete(gomock.Any(), int64(1), uint32(10)).
		Return(expectedErr).
		Times(1)

	orderID, err := service.CheckoutCart(context.Background(), 1)
	require.ErrorIs(t, err, expectedErr)
	require.Equal(t, int64(0), orderID)
}
