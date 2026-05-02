package product

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreateProductOk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, mocks := createProductService(t)

		mocks.productRepository.EXPECT().
			Create(gomock.Any(), &entity.Product{
				Sku:   1,
				Name:  "banana",
				Price: 1000,
			}).
			Return(nil).
			Times(1)

		sku, err := service.CreateProduct(context.Background(), "banana", 1000)
		require.NoError(t, err)
		require.Equal(t, uint32(1), sku)
	})
}

func TestCreateProductRepoError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, mocks := createProductService(t)

		expectedErr := errors.New("db error")

		mocks.productRepository.EXPECT().
			Create(gomock.Any(), &entity.Product{
				Sku:   1,
				Name:  "banana",
				Price: 1000,
			}).
			Return(expectedErr).
			Times(1)

		sku, err := service.CreateProduct(context.Background(), "banana", 1000)
		require.ErrorIs(t, err, expectedErr)
		require.Equal(t, uint32(0), sku)
	})
}

func TestGetProductOk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, mocks := createProductService(t)

		expected := &entity.Product{
			Sku:   10,
			Name:  "apple",
			Price: 2000,
		}

		mocks.productRepository.EXPECT().
			Get(gomock.Any(), uint32(10)).
			Return(expected, nil).
			Times(1)

		got, err := service.GetProduct(context.Background(), 10)
		require.NoError(t, err)
		require.Equal(t, expected, got)
	})
}

func TestGetProductNotFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, mocks := createProductService(t)

		expectedErr := errors.New("not found")

		mocks.productRepository.EXPECT().
			Get(gomock.Any(), uint32(10)).
			Return(nil, expectedErr).
			Times(1)

		got, err := service.GetProduct(context.Background(), 10)
		require.Nil(t, got)
		require.Error(t, err)
		require.ErrorIs(t, err, xerrors.ErrProductNotFound)
		require.ErrorIs(t, err, expectedErr)
	})
}
