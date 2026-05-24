package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	mock "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func setupService(t *testing.T) (*restNotifier, *mock.MockSender) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	sender := mock.NewMockSender(ctrl)

	service := NewRestNotifier(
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
			Status:  "paid",
		}).
		Return(nil)

	err := service.Send(
		context.Background(),
		10,
		20,
		"paid",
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
			Status:  "paid",
		}).
		Return(expectedErr)

	err := service.Send(
		context.Background(),
		10,
		20,
		"paid",
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestNotificationServiceSendStatuses(t *testing.T) {
	statuses := []string{
		"new",
		"awaiting_payment",
		"failed",
		"paid",
		"cancelled",
	}
	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			service, sender := setupService(t)

			sender.EXPECT().
				Send(gomock.Any(), &port.CallbackPayload{
					UserID:  1,
					OrderID: 2,
					Status:  status,
				}).
				Return(nil).
				Times(1)

			err := service.Send(
				context.Background(),
				1,
				2,
				status,
			)

			require.NoError(t, err)
		})
	}
}
