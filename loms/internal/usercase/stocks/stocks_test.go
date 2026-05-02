package stocks

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetStockOk(t *testing.T) {
	service, mocks := createStocksService(t)

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(10)).
		Return(uint64(123), nil).
		Times(1)

	cnt, err := service.GetStock(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, uint64(123), cnt)
}

func TestGetStockRepoError(t *testing.T) {
	service, mocks := createStocksService(t)

	expectedErr := errors.New("db error")

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(10)).
		Return(uint64(0), expectedErr).
		Times(1)

	cnt, err := service.GetStock(context.Background(), 10)
	require.Error(t, err)
	require.Equal(t, uint64(0), cnt)

	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
	require.ErrorIs(t, err, expectedErr)
}

func TestSetStockOk(t *testing.T) {
	service, mocks := createStocksService(t)

	mocks.productRepository.EXPECT().
		Get(gomock.Any(), uint32(10)).
		Return(&entity.Product{Sku: 10, Name: "banana", Price: 100}, nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Set(gomock.Any(), uint32(10), uint64(500)).
		Return(nil).
		Times(1)

	err := service.SetStock(context.Background(), 10, 500)
	require.NoError(t, err)
}

func TestSetStockProductNotFound(t *testing.T) {
	service, mocks := createStocksService(t)

	expectedErr := errors.New("product not found")

	mocks.productRepository.EXPECT().
		Get(gomock.Any(), uint32(10)).
		Return(nil, expectedErr).
		Times(1)

	err := service.SetStock(context.Background(), 10, 500)
	require.Error(t, err)
	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
	require.ErrorIs(t, err, expectedErr)
}

func TestSetStockStocksRepoError(t *testing.T) {
	service, mocks := createStocksService(t)

	expectedErr := errors.New("set error")

	mocks.productRepository.EXPECT().
		Get(gomock.Any(), uint32(10)).
		Return(&entity.Product{Sku: 10, Name: "banana", Price: 100}, nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Set(gomock.Any(), uint32(10), uint64(500)).
		Return(expectedErr).
		Times(1)

	err := service.SetStock(context.Background(), 10, 500)
	require.ErrorIs(t, err, expectedErr)
}
