package loms

import (
	"context"
	"errors"
	"testing"

	lomsMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/loms/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/loms"
	lomsv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func setup(t *testing.T) (*lomsServer, *lomsMocks.MocklomsService) {
	ctrl := gomock.NewController(t)

	service := lomsMocks.NewMocklomsService(ctrl)
	server := NewLomsServer(service)

	return server, service
}

func TestCreateOrderSuccess(t *testing.T) {
	server, service := setup(t)

	req := &lomsv1.CreateOrderRequest{
		UserId: 123,
		Items: []*lomsv1.Item{
			{
				Sku:   1,
				Count: 10,
			},
			{
				Sku:   2,
				Count: 20,
			},
		},
	}

	service.EXPECT().
		Create(gomock.Any(), int64(123), gomock.Any()).
		Return(&entity.Order{ID: 1}, nil).
		Times(1)

	resp, err := server.CreateOrder(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(1), resp.OrderId)
}

func TestCreateOrderEmptyCart(t *testing.T) {
	server, _ := setup(t)

	_, err := server.CreateOrder(context.Background(), &lomsv1.CreateOrderRequest{
		UserId: 1,
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.InvalidArgument, st.Code())
}

func TestCreateOrderNotFound(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, loms.ErrOrderNotFound)

	_, err := server.CreateOrder(context.Background(), &lomsv1.CreateOrderRequest{
		UserId: 1,
		Items: []*lomsv1.Item{
			{
				Sku:   1,
				Count: 10,
			},
			{
				Sku:   2,
				Count: 20,
			},
		},
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestCreateOrderInsufficientStock(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, loms.ErrInsufficientStock)

	_, err := server.CreateOrder(context.Background(), &lomsv1.CreateOrderRequest{
		UserId: 1,
		Items: []*lomsv1.Item{
			{
				Sku:   1,
				Count: 10,
			},
			{
				Sku:   2,
				Count: 20,
			},
		},
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestCreateOrderInternalError(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, errors.New("error"))

	_, err := server.CreateOrder(context.Background(), &lomsv1.CreateOrderRequest{
		UserId: 1,
		Items: []*lomsv1.Item{
			{
				Sku:   1,
				Count: 10,
			},
			{
				Sku:   2,
				Count: 20,
			},
		},
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}

func TestGetOrderSuccess(t *testing.T) {
	server, service := setup(t)

	order := &entity.Order{
		ID:     1,
		UserID: 10,
	}

	service.EXPECT().
		Get(gomock.Any(), int64(1)).
		Return(order, nil)

	resp, err := server.GetOrder(context.Background(), &lomsv1.GetOrderRequest{
		OrderId: 1,
	})

	require.NoError(t, err)
	require.Equal(t, int64(10), resp.UserId)
}

func TestGetOrderNotFound(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Get(gomock.Any(), int64(1)).
		Return(nil, loms.ErrOrderNotFound)

	_, err := server.GetOrder(context.Background(), &lomsv1.GetOrderRequest{
		OrderId: 1,
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestPayOrderSuccess(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Pay(gomock.Any(), int64(1)).
		Return(&entity.Order{ID: 1}, nil)

	_, err := server.PayOrder(context.Background(), &lomsv1.PayOrderRequest{
		OrderId: 1,
	})

	require.NoError(t, err)
}

func TestPayOrderInvalidStatus(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Pay(gomock.Any(), gomock.Any()).
		Return(nil, loms.ErrInvalidStatus)

	_, err := server.PayOrder(context.Background(), &lomsv1.PayOrderRequest{
		OrderId: 1,
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestPayOrderNotFound(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Pay(gomock.Any(), gomock.Any()).
		Return(nil, loms.ErrOrderNotFound)

	_, err := server.PayOrder(context.Background(), &lomsv1.PayOrderRequest{
		OrderId: 1,
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.NotFound, st.Code())
}

func TestCancelOrderSuccess(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Cancel(gomock.Any(), int64(1)).
		Return(&entity.Order{ID: 1}, nil)

	_, err := server.CancelOrder(context.Background(), &lomsv1.CancelOrderRequest{
		OrderId: 1,
	})

	require.NoError(t, err)
}

func TestCancelOrderInvalidStatus(t *testing.T) {
	server, service := setup(t)

	service.EXPECT().
		Cancel(gomock.Any(), gomock.Any()).
		Return(nil, loms.ErrInvalidStatus)

	_, err := server.CancelOrder(context.Background(), &lomsv1.CancelOrderRequest{
		OrderId: 1,
	})

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}
