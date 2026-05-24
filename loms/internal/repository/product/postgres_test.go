package product

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	mock "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/mocks"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/sqlc"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newRepo(ctrl *gomock.Controller) (*postgresProductRepository, *mock.MockQuerier) {
	q := mock.NewMockQuerier(ctrl)
	repo := &postgresProductRepository{
		queries: q,
	}
	return repo, q
}

func TestPostgresProductRepositoryCreateSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	product := &entity.Product{
		Sku:   10,
		Name:  "apple",
		Price: 1000,
	}

	q.EXPECT().
		Create(gomock.Any(), sqlc.CreateParams{
			Sku:   10,
			Name:  "apple",
			Price: 1000,
		}).
		Return(nil)

	err := repo.Create(context.Background(), product)
	require.NoError(t, err)
}

func TestPostgresProductRepositoryCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	product := &entity.Product{Sku: 10, Name: "apple", Price: 1000}

	q.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(errors.New("db error"))

	err := repo.Create(context.Background(), product)
	require.Error(t, err)
}

func TestPostgresProductRepositoryGetSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Get(gomock.Any(), int32(10)).
		Return(sqlc.LomsProduct{
			Sku:   10,
			Name:  "apple",
			Price: 1000,
		}, nil)

	product, err := repo.Get(context.Background(), 10)

	require.NoError(t, err)
	require.Equal(t, uint32(10), product.Sku)
	require.Equal(t, "apple", product.Name)
	require.Equal(t, uint32(1000), product.Price)
}

func TestPostgresProductRepositoryGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		Get(gomock.Any(), gomock.Any()).
		Return(sqlc.LomsProduct{}, errors.New("not found"))

	_, err := repo.Get(context.Background(), 10)

	require.Error(t, err)
}
