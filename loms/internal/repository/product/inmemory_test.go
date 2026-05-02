package product

import (
	"context"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/stretchr/testify/require"
)

func TestInMemoryProductRepositoryCreateSuccess(t *testing.T) {
	repo := NewInMemoryProductRepository()

	product := &entity.Product{
		Sku:   1,
		Name:  "apple",
		Price: 1000,
	}

	err := repo.Create(context.Background(), product)
	require.NoError(t, err)

	got, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)

	require.Equal(t, product.Sku, got.Sku)
	require.Equal(t, product.Name, got.Name)
	require.Equal(t, product.Price, got.Price)
}

func TestInMemoryProductRepositoryCreateDuplicate(t *testing.T) {
	repo := NewInMemoryProductRepository()

	product := &entity.Product{
		Sku:   1,
		Name:  "apple",
		Price: 1000,
	}

	_ = repo.Create(context.Background(), product)

	err := repo.Create(context.Background(), product)

	require.ErrorIs(t, err, xerrors.ErrSkuAlreadyInUse)
}

func TestInMemoryProductRepositoryGetSuccess(t *testing.T) {
	repo := NewInMemoryProductRepository()

	product := &entity.Product{
		Sku:   10,
		Name:  "banana",
		Price: 2000,
	}

	_ = repo.Create(context.Background(), product)

	got, err := repo.Get(context.Background(), 10)

	require.NoError(t, err)
	require.Equal(t, product.Sku, got.Sku)
	require.Equal(t, product.Name, got.Name)
	require.Equal(t, product.Price, got.Price)
}

func TestInMemoryProductRepositoryGetNotFound(t *testing.T) {
	repo := NewInMemoryProductRepository()

	_, err := repo.Get(context.Background(), 999)

	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}
