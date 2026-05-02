package stocks

import (
	"context"
	"errors"
	"testing"

	stocksMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/stocks/mocks"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	stocksv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func setup(t *testing.T) (*stocksServer, *stocksMocks.MockstocksService) {
	ctrl := gomock.NewController(t)

	svc := stocksMocks.NewMockstocksService(ctrl)
	server := NewStocksServer(svc)

	return server, svc
}

func TestGetStockSuccess(t *testing.T) {
	server, service := setup(t)

	req := &stocksv1.GetStockRequest{
		Sku: 10,
	}

	service.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(500), nil).
		Times(1)

	resp, err := server.GetStock(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, uint64(500), resp.Count)
}

func TestGetStockNotFound(t *testing.T) {
	server, service := setup(t)

	req := &stocksv1.GetStockRequest{
		Sku: 10,
	}

	service.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(0), xerrors.ErrProductNotFound).
		Times(1)

	resp, err := server.GetStock(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestGetStockInternalError(t *testing.T) {
	server, service := setup(t)

	req := &stocksv1.GetStockRequest{
		Sku: 10,
	}

	expectedErr := errors.New("db error")

	service.EXPECT().
		GetStock(gomock.Any(), uint32(10)).
		Return(uint64(0), expectedErr).
		Times(1)

	resp, err := server.GetStock(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}

func TestSetStockSuccess(t *testing.T) {
	server, service := setup(t)

	req := &stocksv1.SetStockRequest{
		Sku:   10,
		Count: 777,
	}

	service.EXPECT().
		SetStock(gomock.Any(), uint32(10), uint64(777)).
		Return(nil).
		Times(1)

	resp, err := server.SetStock(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestSetStockInternalError(t *testing.T) {
	server, service := setup(t)

	req := &stocksv1.SetStockRequest{
		Sku:   10,
		Count: 777,
	}

	expectedErr := errors.New("service error")

	service.EXPECT().
		SetStock(gomock.Any(), uint32(10), uint64(777)).
		Return(expectedErr).
		Times(1)

	resp, err := server.SetStock(context.Background(), req)
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}
