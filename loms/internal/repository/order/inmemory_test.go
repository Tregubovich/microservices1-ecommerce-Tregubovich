package order

import (
	"context"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/stretchr/testify/require"
)

func TestInMemoryOrderRepositoryCreateSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusNew,
	}

	err := repo.Create(context.Background(), order)
	require.NoError(t, err)

	got, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)

	require.Equal(t, order.ID, got.ID)
	require.Equal(t, order.UserID, got.UserID)
}

func TestInMemoryOrderRepositoryCreateDuplicate(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusNew,
	}

	_ = repo.Create(context.Background(), order)

	err := repo.Create(context.Background(), order)

	require.ErrorIs(t, err, xerrors.ErrOrderAlreadyExists)
}

func TestInMemoryOrderRepositoryGetNotFound(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	_, err := repo.Get(context.Background(), 999)

	require.ErrorIs(t, err, xerrors.ErrOrderNotFound)
}

func TestInMemoryOrderRepositoryGetSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusNew,
	}

	_ = repo.Create(context.Background(), order)

	got, err := repo.Get(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, order.ID, got.ID)
	require.Equal(t, order.Status, got.Status)
}

func TestInMemoryOrderRepositoryUpdateStatusSuccess(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusNew,
	}

	_ = repo.Create(context.Background(), order)

	err := repo.UpdateStatus(context.Background(), 1, entity.StatusPaid)
	require.NoError(t, err)

	got, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)

	require.Equal(t, entity.StatusPaid, got.Status)
}

func TestInMemoryOrderRepositoryUpdateStatusNotFound(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	err := repo.UpdateStatus(context.Background(), 1, entity.StatusPaid)

	require.ErrorIs(t, err, xerrors.ErrOrderNotFound)
}
