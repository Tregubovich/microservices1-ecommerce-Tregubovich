package stocks

import (
	"context"
	"testing"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/stretchr/testify/require"
)

func TestInMemoryStocksSetAndGet(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	err := repo.Set(context.Background(), 1, 100)
	require.NoError(t, err)

	got, err := repo.Get(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, uint64(100), got)
}

func TestInMemoryStocksGetNotFound(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	_, err := repo.Get(context.Background(), 999)

	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}

func TestInMemoryStocksReserveSuccess(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	_ = repo.Set(context.Background(), 1, 100)

	err := repo.Reserve(context.Background(), 1, 30)
	require.NoError(t, err)

	got, _ := repo.Get(context.Background(), 1)
	require.Equal(t, uint64(70), got)
}

func TestInMemoryStocksReserveNotFound(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	err := repo.Reserve(context.Background(), 1, 10)

	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}

func TestInMemoryStocksReserveInsufficient(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	_ = repo.Set(context.Background(), 1, 10)

	err := repo.Reserve(context.Background(), 1, 50)

	require.ErrorIs(t, err, xerrors.ErrInsufficientStock)
}

func TestInMemoryStocksReleaseSuccess(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	_ = repo.Set(context.Background(), 1, 10)

	err := repo.Release(context.Background(), 1, 5)
	require.NoError(t, err)

	got, _ := repo.Get(context.Background(), 1)
	require.Equal(t, uint64(15), got)
}

func TestInMemoryStocksReleaseNotFound(t *testing.T) {
	repo := NewInMemoryStocksRepository()

	err := repo.Release(context.Background(), 1, 5)

	require.ErrorIs(t, err, xerrors.ErrProductNotFound)
}
