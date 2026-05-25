package loms

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func expectNotification(
	t *testing.T,
	mocks *Mocks,
	orderID int64,
	userID int64,
	status port.OrderStatus,
) {
	t.Helper()

	key := strconv.FormatInt(orderID, 10) + "_" + string(status)

	mocks.outboxRepository.EXPECT().
		SendMessage(
			gomock.Any(),
			key,
			entity.KindNotification,
			gomock.Any(),
		).
		DoAndReturn(func(
			ctx context.Context,
			gotKey string,
			kind entity.Kind,
			msg []byte,
		) error {
			var notif port.Notification

			err := json.Unmarshal(msg, &notif)
			require.NoError(t, err)

			require.Equal(t, orderID, notif.OrderID)
			require.Equal(t, userID, notif.UserID)
			require.Equal(t, status, notif.Status)

			return nil
		}).
		Times(1)
}

func TestCreateOk(t *testing.T) {
	service, mocks := createLOMSService(t)

	items := []*entity.Item{
		{Sku: 1, Amount: 10},
	}

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(1)).
		Return(uint64(100), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, userId int64, gotItems []*entity.Item) (*entity.Order, error) {
			require.Equal(t, int64(123), userId)
			require.Equal(t, items, gotItems)
			return &entity.Order{
				ID:        1,
				UserID:    userId,
				Status:    entity.StatusAwaitingPayment,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Items:     gotItems,
			}, nil
		}).
		Times(1)

	expectNotification(t, mocks, 1, 123, port.OrderStatusAwaitingPayment)

	order, err := service.Create(context.Background(), 123, items)
	require.NoError(t, err)
	require.NotNil(t, order)
	require.Equal(t, int64(1), order.ID)
}

func TestCreateReserveError(t *testing.T) {
	service, mocks := createLOMSService(t)

	items := []*entity.Item{
		{Sku: 1, Amount: 10},
		{Sku: 2, Amount: 20},
	}

	expectedErr := errors.New("reserve error")

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(1)).
		Return(uint64(100), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(1), uint32(10)).
		Return(expectedErr).
		Times(1)

	order, err := service.Create(context.Background(), 12345, items)
	require.Nil(t, order)
	require.ErrorIs(t, err, expectedErr)
}

func TestCreateReserveSecondItemError(t *testing.T) {
	service, mocks := createLOMSService(t)

	items := []*entity.Item{
		{Sku: 1, Amount: 10},
		{Sku: 2, Amount: 20},
	}

	expectedErr := errors.New("reserve error")

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(1)).
		Return(uint64(100), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(2)).
		Return(uint64(200), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(2), uint32(20)).
		Return(expectedErr).
		Times(1)

	order, err := service.Create(context.Background(), 12345, items)
	require.Nil(t, order)
	require.ErrorIs(t, err, expectedErr)
}

func TestCreateOrderRepositoryError(t *testing.T) {
	service, mocks := createLOMSService(t)

	items := []*entity.Item{
		{Sku: 1, Amount: 10},
		{Sku: 2, Amount: 20},
	}

	expectedErr := errors.New("db error")

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(1)).
		Return(uint64(100), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Get(gomock.Any(), uint32(2)).
		Return(uint64(200), nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Reserve(gomock.Any(), uint32(2), uint32(20)).
		Return(nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, expectedErr).
		Times(1)

	order, err := service.Create(context.Background(), 12345, items)
	require.Nil(t, order)
	require.ErrorIs(t, err, expectedErr)
}

func TestCreateSendNotificationError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, mocks := createLOMSService(t)

		items := []*entity.Item{
			{Sku: 1, Amount: 10},
		}

		expectedErr := errors.New("outbox error")

		mocks.stocksRepository.EXPECT().
			Get(gomock.Any(), uint32(1)).
			Return(uint64(100), nil).
			Times(1)

		mocks.stocksRepository.EXPECT().
			Reserve(gomock.Any(), uint32(1), uint32(10)).
			Return(nil).
			Times(1)

		mocks.orderRepository.EXPECT().
			Create(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, userId int64, gotItems []*entity.Item) (*entity.Order, error) {
				require.Equal(t, int64(12345), userId)
				require.Equal(t, items, gotItems)
				return &entity.Order{
					ID:        1,
					UserID:    userId,
					Status:    entity.StatusAwaitingPayment,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					Items:     gotItems,
				}, nil
			}).
			Times(1)

		expectedMsg, err := json.Marshal(&port.Notification{
			OrderID: 1,
			UserID:  12345,
			Status:  port.OrderStatusAwaitingPayment,
		})
		require.NoError(t, err)

		mocks.outboxRepository.EXPECT().
			SendMessage(gomock.Any(), "1_awaiting_payment", entity.KindNotification, expectedMsg).
			Return(expectedErr).
			Times(1)

		order, err := service.Create(context.Background(), 12345, items)
		require.Nil(t, order)
		require.ErrorIs(t, err, expectedErr)
	})
}

func TestGetOk(t *testing.T) {
	service, mocks := createLOMSService(t)

	expectedOrder := &entity.Order{
		ID:     10,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
		Items:  []*entity.Item{},
	}

	mocks.orderRepository.EXPECT().
		Get(gomock.Any(), int64(10)).
		Return(expectedOrder, nil).
		Times(1)

	order, err := service.Get(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, expectedOrder, order)
}

func TestGetNotFound(t *testing.T) {
	service, mocks := createLOMSService(t)

	expectedErr := errors.New("db error")

	mocks.orderRepository.EXPECT().
		Get(gomock.Any(), int64(10)).
		Return(nil, expectedErr).
		Times(1)

	order, err := service.Get(context.Background(), 10)
	require.Nil(t, order)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrOrderNotFound)
	require.ErrorIs(t, err, expectedErr)
}

func TestUpdateStatusOk(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
		Items: []*entity.Item{
			{Sku: 1, Amount: 10},
		},
	}

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		SetStatus(gomock.Any(), int64(1), entity.StatusPaid).
		Return(nil).
		Times(1)

	expectNotification(t, mocks, 1, 100, port.OrderStatusPaid)

	got, err := service.UpdateStatus(context.Background(), 1, entity.StatusPaid)
	require.NoError(t, err)
	require.Equal(t, order, got)
}

func TestUpdateStatusOrderNotFound(t *testing.T) {
	service, mocks := createLOMSService(t)

	expectedErr := errors.New("not found")

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(nil, expectedErr).
		Times(1)

	got, err := service.UpdateStatus(context.Background(), 1, entity.StatusPaid)
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrOrderNotFound)
}

func TestUpdateStatusInvalidStatus(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusPaid,
	}

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	got, err := service.UpdateStatus(context.Background(), 1, entity.StatusCancelled)
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrInvalidStatus)
}

func TestUpdateStatusRepoError(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
	}

	expectedErr := errors.New("update error")

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		SetStatus(gomock.Any(), int64(1), entity.StatusPaid).
		Return(expectedErr).
		Times(1)

	got, err := service.UpdateStatus(context.Background(), 1, entity.StatusPaid)
	require.Nil(t, got)
	require.ErrorIs(t, err, expectedErr)
}

func TestPayCallsUpdateStatus(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
	}

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		SetStatus(gomock.Any(), int64(1), entity.StatusPaid).
		Return(nil).
		Times(1)

	expectNotification(t, mocks, 1, 100, port.OrderStatusPaid)

	got, err := service.Pay(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, order, got)
}

func TestCancelOk(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
		Items: []*entity.Item{
			{Sku: 1, Amount: 10},
			{Sku: 2, Amount: 20},
		},
	}

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		SetStatus(gomock.Any(), int64(1), entity.StatusCancelled).
		Return(nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Release(gomock.Any(), uint32(1), uint32(10)).
		Return(nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Release(gomock.Any(), uint32(2), uint32(20)).
		Return(nil).
		Times(1)

	expectNotification(t, mocks, 1, 100, port.OrderStatusCancelled)

	got, err := service.Cancel(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, order, got)
}

func TestCancelUpdateStatusError(t *testing.T) {
	service, mocks := createLOMSService(t)

	expectedErr := errors.New("some error")

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(nil, expectedErr).
		Times(1)

	got, err := service.Cancel(context.Background(), 1)
	require.Nil(t, got)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrOrderNotFound)
}

func TestCancelReleaseError(t *testing.T) {
	service, mocks := createLOMSService(t)

	order := &entity.Order{
		ID:     1,
		UserID: 100,
		Status: entity.StatusAwaitingPayment,
		Items: []*entity.Item{
			{Sku: 1, Amount: 10},
			{Sku: 2, Amount: 20},
		},
	}

	expectedErr := errors.New("release error")

	mocks.orderRepository.EXPECT().
		GetForUpdate(gomock.Any(), int64(1)).
		Return(order, nil).
		Times(1)

	mocks.orderRepository.EXPECT().
		SetStatus(gomock.Any(), int64(1), entity.StatusCancelled).
		Return(nil).
		Times(1)

	mocks.stocksRepository.EXPECT().
		Release(gomock.Any(), uint32(1), uint32(10)).
		Return(expectedErr).
		Times(1)

	expectNotification(t, mocks, 1, 100, port.OrderStatusCancelled)

	got, err := service.Cancel(context.Background(), 1)
	require.Nil(t, got)
	require.ErrorIs(t, err, expectedErr)
}

func TestNotificationHandlerOk(t *testing.T) {
	service, mocks := createLOMSService(t)

	body := &port.Notification{
		OrderID: 100,
		UserID:  200,
		Status:  port.OrderStatusAwaitingPayment,
	}

	data, err := json.Marshal(body)
	require.NoError(t, err)

	mocks.notificationClient.EXPECT().
		SendNotification(gomock.Any(), port.Notification{
			OrderID: int64(100),
			UserID:  int64(200),
			Status:  port.OrderStatusAwaitingPayment,
		}).
		Return(nil).
		Times(1)

	err = service.NotificationHandler(context.Background(), data)
	require.NoError(t, err)
}

func TestNotificationHandlerInvalidJSON(t *testing.T) {
	service, _ := createLOMSService(t)

	err := service.NotificationHandler(context.Background(), []byte("{invalid json"))
	require.Error(t, err)
}

func TestNotificationHandlerClientError(t *testing.T) {
	service, mocks := createLOMSService(t)

	body := &port.Notification{
		OrderID: 100,
		UserID:  200,
		Status:  port.OrderStatusPaid,
	}

	data, err := json.Marshal(body)
	require.NoError(t, err)

	expectedErr := errors.New("grpc error")

	mocks.notificationClient.EXPECT().
		SendNotification(gomock.Any(), port.Notification{
			OrderID: int64(100),
			UserID:  int64(200),
			Status:  port.OrderStatusPaid,
		}).
		Return(expectedErr).
		Times(1)

	err = service.NotificationHandler(context.Background(), data)
	require.ErrorIs(t, err, expectedErr)
}
