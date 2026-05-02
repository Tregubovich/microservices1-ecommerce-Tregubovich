package notifications

import (
	"context"
	"errors"
	"testing"

	mock "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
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

	expected := &entity.CallbackPayload{
		UserID:  10,
		OrderID: 20,
		Status:  string(notifications.OrderStatus_ORDER_STATUS_PAID),
	}

	service.EXPECT().
		Send(gomock.Any(), expected).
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
		Send(gomock.Any(), gomock.Any()).
		Return(errors.New("send failed"))

	resp, err := server.SendNotification(context.Background(), req)

	require.Error(t, err)
	require.Nil(t, resp)
}
