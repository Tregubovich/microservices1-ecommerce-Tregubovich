package notifications

import (
	"context"
	"errors"
	"testing"

	mock "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications/mocks"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/emptypb"
)

func setupServer(t *testing.T) (*notificationsServer, *mock.MocknotificationsService) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	service := mock.NewMocknotificationsService(ctrl)

	server := NewNotificationsServer(service)

	return server, service
}

func TestSendNotificationSuccess(t *testing.T) {
	server, service := setupServer(t)

	req := &notifications.SendNotificationRequest{
		UserId:  10,
		OrderId: 20,
		Status:  notifications.OrderStatus_ORDER_STATUS_PAID,
	}

	service.EXPECT().
		Send(gomock.Any(), int64(10), int64(20), "paid").
		Return(nil)

	resp, err := server.SendNotification(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, &emptypb.Empty{}, resp)
}

func TestSendNotificationServiceError(t *testing.T) {
	server, service := setupServer(t)

	req := &notifications.SendNotificationRequest{
		UserId:  10,
		OrderId: 20,
		Status:  notifications.OrderStatus_ORDER_STATUS_PAID,
	}

	service.EXPECT().
		Send(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(errors.New("send failed"))

	resp, err := server.SendNotification(context.Background(), req)

	require.Error(t, err)
	require.Nil(t, resp)
}

func TestSendNotificationStatuses(t *testing.T) {
	statuses := []struct {
		status        string
		requestStatus notifications.OrderStatus
	}{
		{
			status:        "new",
			requestStatus: notifications.OrderStatus_ORDER_STATUS_NEW,
		},
		{
			status:        "awaiting payment",
			requestStatus: notifications.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT,
		},
		{
			status:        "failed",
			requestStatus: notifications.OrderStatus_ORDER_STATUS_FAILED,
		},
		{
			status:        "paid",
			requestStatus: notifications.OrderStatus_ORDER_STATUS_PAID,
		},
		{
			status:        "cancelled",
			requestStatus: notifications.OrderStatus_ORDER_STATUS_CANCELLED,
		},
	}

	for _, tt := range statuses {
		t.Run(tt.status, func(t *testing.T) {
			server, service := setupServer(t)

			req := &notifications.SendNotificationRequest{
				UserId:  10,
				OrderId: 20,
				Status:  tt.requestStatus,
			}

			service.EXPECT().
				Send(gomock.Any(), int64(10), int64(20), tt.status).
				Return(nil).
				Times(1)

			resp, err := server.SendNotification(context.Background(), req)

			require.NoError(t, err)
			require.Equal(t, &emptypb.Empty{}, resp)
		})
	}
}
