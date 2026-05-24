package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	mock "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/mocks"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/sqlc"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newRepo(ctrl *gomock.Controller) (*postgresCartRepository, *mock.MockQuerier) {
	q := mock.NewMockQuerier(ctrl)
	repo := &postgresCartRepository{queries: q}
	return repo, q
}

func TestPostgresCartRepositoryAdd(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	item := &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	}

	q.EXPECT().
		Add(gomock.Any(), sqlc.AddParams{
			UserID: 1,
			Sku:    10,
			Amount: 2,
			Name:   "apple",
			Price:  1000,
		}).
		Return(nil)

	err := repo.Add(context.Background(), 1, item)
	require.NoError(t, err)
}

func TestPostgresCartRepositoryAddError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	item := &entity.Item{
		Sku:    10,
		Amount: 2,
		Name:   "apple",
		Price:  1000,
	}

	expectedErr := errors.New("db error")

	q.EXPECT().
		Add(gomock.Any(), gomock.Any()).
		Return(expectedErr)

	err := repo.Add(context.Background(), 1, item)
	require.ErrorIs(t, err, expectedErr)
}

func TestPostgresCartRepositoryDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Delete(gomock.Any(), sqlc.DeleteParams{
			UserID: 1,
			Sku:    10,
		}).
		Return(nil)

	err := repo.Delete(context.Background(), 1, 10)
	require.NoError(t, err)
}

func TestPostgresCartRepositoryDeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	expectedErr := errors.New("delete error")

	q.EXPECT().
		Delete(gomock.Any(), gomock.Any()).
		Return(expectedErr)

	err := repo.Delete(context.Background(), 1, 10)
	require.ErrorIs(t, err, expectedErr)
}

func TestPostgresCartRepositoryListItems(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		ListItems(gomock.Any(), int64(1)).
		Return([]sqlc.CartItem{
			{Sku: 10, Amount: 2, Name: "apple", Price: 1000},
			{Sku: 20, Amount: 1, Name: "banana", Price: 2000},
		}, nil)

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)

	require.Len(t, items, 2)

	require.Equal(t, uint32(10), items[0].Sku)
	require.Equal(t, uint32(2), items[0].Amount)
	require.Equal(t, "apple", items[0].Name)
	require.Equal(t, uint32(1000), items[0].Price)

	require.Equal(t, uint32(20), items[1].Sku)
	require.Equal(t, uint32(1), items[1].Amount)
	require.Equal(t, "banana", items[1].Name)
	require.Equal(t, uint32(2000), items[1].Price)
}

func TestPostgresCartRepositoryListItemsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	expectedErr := errors.New("db error")

	q.EXPECT().
		ListItems(gomock.Any(), gomock.Any()).
		Return(nil, expectedErr)

	items, err := repo.ListItems(context.Background(), 1)
	require.Nil(t, items)
	require.ErrorIs(t, err, expectedErr)
}
