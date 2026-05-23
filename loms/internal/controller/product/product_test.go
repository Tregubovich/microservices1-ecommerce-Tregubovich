package product

import (
	"context"
	"errors"
	"testing"

	productMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/product/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/product"
	productv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func setup(t *testing.T) (*productServer, *productMocks.MockproductService) {
	ctrl := gomock.NewController(t)

	svc := productMocks.NewMockproductService(ctrl)
	server := NewProductServer(svc)

	return server, svc
}

func TestCreateProductSuccess(t *testing.T) {
	server, service := setup(t)

	req := &productv1.CreateProductRequest{
		Name:  "banana",
		Price: 1000,
	}

	service.EXPECT().
		CreateProduct(gomock.Any(), "banana", uint32(1000)).
		Return(uint32(10), nil).
		Times(1)

	resp, err := server.CreateProduct(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, uint32(10), resp.Sku)
}

func TestCreateProductInternalError(t *testing.T) {
	server, service := setup(t)

	req := &productv1.CreateProductRequest{
		Name:  "banana",
		Price: 1000,
	}

	expectedErr := errors.New("db error")

	service.EXPECT().
		CreateProduct(gomock.Any(), "banana", uint32(1000)).
		Return(uint32(0), expectedErr).
		Times(1)

	resp, err := server.CreateProduct(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}

func TestGetProductSuccess(t *testing.T) {
	server, service := setup(t)

	req := &productv1.GetProductRequest{
		Sku: 10,
	}

	service.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return(&entity.Product{
			Sku:   10,
			Name:  "apple",
			Price: 2000,
		}, nil).
		Times(1)

	resp, err := server.GetProduct(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, "apple", resp.Name)
	require.Equal(t, uint32(2000), resp.Price)
}

func TestGetProductNotFound(t *testing.T) {
	server, service := setup(t)

	req := &productv1.GetProductRequest{
		Sku: 10,
	}

	service.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return(nil, product.ErrProductNotFound).
		Times(1)

	resp, err := server.GetProduct(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestGetProductInternalError(t *testing.T) {
	server, service := setup(t)

	req := &productv1.GetProductRequest{
		Sku: 10,
	}

	expectedErr := errors.New("db error")

	service.EXPECT().
		GetProduct(gomock.Any(), uint32(10)).
		Return(nil, expectedErr).
		Times(1)

	resp, err := server.GetProduct(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}
