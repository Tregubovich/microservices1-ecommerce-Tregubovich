package order

import (
	"context"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/stretchr/testify/require"
)

func TestInMemoryOrderRepositoryCreateSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	userID := int64(100)
	items := []*entity.Item{
		{
			Sku:    1,
			Amount: 10,
		},
		{
			Sku:    2,
			Amount: 20,
		},
	}

	_, err := repo.Create(context.Background(), userID, items)
	require.NoError(t, err)

	order, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)

	require.Equal(t, userID, order.UserID)
	require.Equal(t, items, order.Items)
}

func TestInMemoryOrderRepositoryGetNotFound(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	_, err := repo.Get(context.Background(), 999)

	require.ErrorIs(t, err, ErrOrderNotFound)
}

func TestInMemoryOrderRepositoryGetSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	userID := int64(100)
	items := []*entity.Item{
		{
			Sku:    1,
			Amount: 10,
		},
		{
			Sku:    2,
			Amount: 20,
		},
	}

	createdOrder, err := repo.Create(context.Background(), userID, items)
	require.NoError(t, err)

	order, err := repo.Get(context.Background(), createdOrder.ID)
	require.NoError(t, err)

	require.Equal(t, userID, order.UserID)
	require.Equal(t, items, order.Items)
}

func TestInMemoryOrderRepositoryUpdateStatusSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	userID := 100
	items := []*entity.Item{
		{
			Sku:    1,
			Amount: 10,
		},
		{
			Sku:    2,
			Amount: 20,
		},
	}

	_, err := repo.Create(context.Background(), int64(userID), items)
	require.NoError(t, err)

	err = repo.SetStatus(context.Background(), 1, entity.StatusPaid)
	require.NoError(t, err)

	got, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)

	require.Equal(t, entity.StatusPaid, got.Status)
}

func TestInMemoryOrderRepositoryUpdateStatusNotFound(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	err := repo.SetStatus(context.Background(), 1, entity.StatusPaid)

	require.ErrorIs(t, err, ErrOrderNotFound)
}
