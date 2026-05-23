package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	mock "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func setupService(t *testing.T) (*notificationService, *mock.MockSender) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	sender := mock.NewMockSender(ctrl)

	service := NewNotificationService(
		&config.Config{},
		sender,
	)

	return service, sender
}

func TestNotificationServiceSendSuccess(t *testing.T) {
	service, sender := setupService(t)

	sender.EXPECT().
		Send(gomock.Any(), &port.CallbackPayload{
			UserID:  10,
			OrderID: 20,
			Status:  port.StatusPaid,
		}).
		Return(nil)

	err := service.Send(
		context.Background(),
		10,
		20,
		entity.StatusPaid,
	)

	require.NoError(t, err)
}

func TestNotificationServiceSendError(t *testing.T) {
	service, sender := setupService(t)

	expectedErr := errors.New("sender error")

	sender.EXPECT().
		Send(gomock.Any(), &port.CallbackPayload{
			UserID:  10,
			OrderID: 20,
			Status:  port.StatusPaid,
		}).
		Return(expectedErr)

	err := service.Send(
		context.Background(),
		10,
		20,
		entity.StatusPaid,
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestNotificationServiceSendCancelledStatus(t *testing.T) {
	service, sender := setupService(t)

	sender.EXPECT().
		Send(gomock.Any(), &port.CallbackPayload{
			UserID:  1,
			OrderID: 2,
			Status:  port.StatusCancelled,
		}).
		Return(nil)

	err := service.Send(
		context.Background(),
		1,
		2,
		entity.StatusCancelled,
	)

	require.NoError(t, err)
}
