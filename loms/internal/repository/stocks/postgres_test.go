package stocks

import (
	"context"
	"errors"
	"testing"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	mock "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/mocks"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/sqlc"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newRepo(ctrl *gomock.Controller) (*postgresStocksRepository, *mock.MockQuerier) {
	q := mock.NewMockQuerier(ctrl)
	repo := &postgresStocksRepository{
		queries: q,
	}
	return repo, q
}

func TestPostgresStocksGetSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Get(gomock.Any(), int32(1)).
		Return(int64(100), nil)

	got, err := repo.Get(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, uint64(100), got)
}

func TestPostgresStocksGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Get(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("db error"))

	_, err := repo.Get(context.Background(), 1)

	require.Error(t, err)
}

func TestPostgresStocksSetSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Set(gomock.Any(), sqlc.SetParams{
			Sku:   1,
			Count: 100,
		}).
		Return(nil)

	err := repo.Set(context.Background(), 1, 100)

	require.NoError(t, err)
}

func TestPostgresStocksSetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Set(gomock.Any(), gomock.Any()).
		Return(errors.New("db error"))

	err := repo.Set(context.Background(), 1, 100)

	require.Error(t, err)
}

func TestPostgresStocksReserveSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Reserve(gomock.Any(), sqlc.ReserveParams{
			Sku:    1,
			Amount: 10,
		}).
		Return(int64(1), nil)

	err := repo.Reserve(context.Background(), 1, 10)

	require.NoError(t, err)
}

func TestPostgresStocksReserveInsufficient(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Reserve(gomock.Any(), gomock.Any()).
		Return(int64(0), nil)

	err := repo.Reserve(context.Background(), 1, 10)

	require.ErrorIs(t, err, xerrors.ErrInsufficientStock)
}

func TestPostgresStocksReserveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Reserve(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("db error"))

	err := repo.Reserve(context.Background(), 1, 10)

	require.Error(t, err)
}

func TestPostgresStocksReleaseSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Release(gomock.Any(), sqlc.ReleaseParams{
			Sku:    1,
			Amount: 10,
		}).
		Return(int64(0), nil)

	err := repo.Release(context.Background(), 1, 10)

	require.NoError(t, err)
}

func TestPostgresStocksReleaseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Release(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("db error"))

	err := repo.Release(context.Background(), 1, 10)

	require.Error(t, err)
}
