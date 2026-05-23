package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	mock "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order/mocks"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newRepo(ctrl *gomock.Controller) (*postgresOrderRepository, *mock.MockQuerier) {
	q := mock.NewMockQuerier(ctrl)
	repo := &postgresOrderRepository{
		queries: q,
	}
	return repo, q
}

func TestPostgresOrderRepositoryCreateSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	order := &entity.Order{
		ID:     1,
		UserID: 10,
		Status: entity.StatusAwaitingPayment,
		Items: []*entity.Item{
			{Sku: 1, Amount: 2},
			{Sku: 2, Amount: 3},
		},
	}

	q.EXPECT().
		Create(gomock.Any(), sqlc.CreateParams{
			ID:     1,
			UserID: 10,
			Status: sqlc.LomsOrderStatusAwaitingpayment,
		}).
		Return(nil)

	q.EXPECT().
		AddItem(gomock.Any(), sqlc.AddItemParams{
			OrderID: 1,
			Sku:     1,
			Amount:  2,
		}).
		Return(nil)

	q.EXPECT().
		AddItem(gomock.Any(), sqlc.AddItemParams{
			OrderID: 1,
			Sku:     2,
			Amount:  3,
		}).
		Return(nil)

	got, err := repo.Create(context.Background(), order.UserID, order.Items)
	require.NoError(t, err)

	require.Equal(t, order.UserID, got.UserID)
	require.Equal(t, order.Status, got.Status)
	require.Equal(t, order.Items, got.Items)
}

func TestPostgresOrderRepositoryCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(errors.New("db error"))

	_, err := repo.Create(context.Background(), 10, []*entity.Item{})
	require.Error(t, err)
}

func TestPostgresOrderRepositoryCreateItemError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	order := &entity.Order{
		ID:     1,
		UserID: 10,
		Items: []*entity.Item{
			{Sku: 1, Amount: 2},
		},
	}

	q.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(nil)

	q.EXPECT().
		AddItem(gomock.Any(), gomock.Any()).
		Return(errors.New("item error"))

	_, err := repo.Create(context.Background(), order.UserID, order.Items)
	require.Error(t, err)
}

func TestPostgresOrderRepositoryGetSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	now := time.Now()

	q.EXPECT().
		Get(gomock.Any(), int64(1)).
		Return(sqlc.LomsOrder{
			ID:     1,
			UserID: 10,
			Status: sqlc.LomsOrderStatusPaid,
			CreatedAt: pgtype.Timestamptz{
				Time:  now,
				Valid: true,
			},
			UpdatedAt: pgtype.Timestamptz{
				Time:  now,
				Valid: true,
			},
		}, nil)

	q.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return([]sqlc.ListItemsRow{
			{Sku: 1, Amount: 2},
		}, nil)

	order, err := repo.Get(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, int64(1), order.ID)
	require.Equal(t, entity.StatusPaid, order.Status)
	require.Len(t, order.Items, 1)
}

func TestPostgresOrderRepositoryGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Get(gomock.Any(), int64(1)).
		Return(sqlc.LomsOrder{}, errors.New("not found"))

	_, err := repo.Get(context.Background(), 1)
	require.Error(t, err)
}

func TestPostgresOrderRepositoryGetForUpdateSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	now := time.Now()

	q.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(sqlc.LomsOrder{
			ID:        1,
			UserID:    10,
			Status:    sqlc.LomsOrderStatusAwaitingpayment,
			CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			UpdatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		}, nil)

	q.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return([]sqlc.ListItemsRow{}, nil)

	order, err := repo.GetForUpdate(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, entity.StatusAwaitingPayment, order.Status)
}

func TestPostgresOrderRepositoryUpdateStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		UpdateStatus(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, params sqlc.UpdateStatusParams) error {
			require.Equal(t, int64(1), params.ID)
			require.Equal(t, sqlc.LomsOrderStatusCancelled, params.Status)
			return nil
		})

	err := repo.SetStatus(context.Background(), 1, entity.StatusCancelled)

	require.NoError(t, err)
}
