package cart

import (
	"context"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	"github.com/stretchr/testify/require"
)

func TestInMemoryCartRepositoryAddCreatesCart(t *testing.T) {
	repo := NewInMemoryCartRepository()

	err := repo.Add(context.Background(), 1, &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	})

	require.NoError(t, err)

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)

	require.Len(t, items, 1)
	require.Equal(t, uint32(10), items[0].Sku)
}

func TestInMemoryCartRepositoryAddMultipleItems(t *testing.T) {
	repo := NewInMemoryCartRepository()

	_ = repo.Add(context.Background(), 1, &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	})

	_ = repo.Add(context.Background(), 1, &entity.Item{
		Sku:    20,
		Amount: 3,
		Name:   "banana",
		Price:  2000,
	})

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)

	require.Len(t, items, 2)
}

func TestInMemoryCartRepositoryDeleteNotInCart(t *testing.T) {
	repo := NewInMemoryCartRepository()

	err := repo.Delete(context.Background(), 1, 10)

	require.ErrorIs(t, err, xerrors.ErrItemNotInCart)
}

func TestInMemoryCartRepositoryDeleteSuccess(t *testing.T) {
	repo := NewInMemoryCartRepository()

	_ = repo.Add(context.Background(), 1, &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	})

	err := repo.Delete(context.Background(), 1, 10)
	require.NoError(t, err)

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)

	require.Len(t, items, 0)
}

func TestInMemoryCartRepositoryListEmptyCart(t *testing.T) {
	repo := NewInMemoryCartRepository()

	items, err := repo.ListItems(context.Background(), 1)

	require.NoError(t, err)
	require.Len(t, items, 0)
}

func TestInMemoryCartRepositoryListItems(t *testing.T) {
	repo := NewInMemoryCartRepository()

	_ = repo.Add(context.Background(), 1, &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	})

	_ = repo.Add(context.Background(), 1, &entity.Item{
		Sku:    20,
		Amount: 1,
		Name:   "banana",
		Price:  2000,
	})

	items, err := repo.ListItems(context.Background(), 1)

	require.NoError(t, err)
	require.Len(t, items, 2)
}
