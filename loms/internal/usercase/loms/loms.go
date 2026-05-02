package loms

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
)

type (
	orderRepository interface {
		Create(ctx context.Context, order *entity.Order) error
		Get(ctx context.Context, id int64) (*entity.Order, error)
		GetForUpdate(ctx context.Context, id int64) (*entity.Order, error)
		UpdateStatus(ctx context.Context, id int64, status entity.OrderStatus) error
	}

	stocksRepository interface {
		Get(ctx context.Context, sku uint32) (uint64, error)
		Set(ctx context.Context, sku uint32, amount uint64) error
		Reserve(ctx context.Context, sku uint32, amount uint32) error
		Release(ctx context.Context, sku uint32, amount uint32) error
	}

	outboxRepository interface {
		SendMessage(ctx context.Context, idempotencyKey string, kind entity.Kind, message []byte) error
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}

	notificationClient interface {
		SendNotification(ctx context.Context, userID, orderID int64, status port.OrderStatus) error
	}
)
type lomsService struct {
	orderRepository    orderRepository
	stocksRepository   stocksRepository
	transactor         transactor
	outboxRepository   outboxRepository
	notificationClient notificationClient

	nextID int64
}

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
	transactor transactor,
	outboxRepository outboxRepository,
	notificationClient notificationClient,
) *lomsService {
	return &lomsService{
		orderRepository:    orderRepository,
		stocksRepository:   stocksRepository,
		transactor:         transactor,
		outboxRepository:   outboxRepository,
		notificationClient: notificationClient,
	}
}

func (l *lomsService) Create(ctx context.Context, userID int64, items []*entity.Item) (*entity.Order, error) {
	l.nextID++
	curTime := time.Now()
	order := &entity.Order{
		ID:        l.nextID,
		UserID:    userID,
		Status:    entity.StatusAwaitingPayment,
		CreatedAt: curTime,
		UpdatedAt: curTime,
		Items:     items,
	}

	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range items {
			if err := l.stocksRepository.Reserve(ctx, item.Sku, item.Amount); err != nil {
				return err
			}
		}

		if o, _ := l.orderRepository.Get(ctx, order.ID); o != nil {
			return xerrors.ErrOrderAlreadyExists
		}

		if err := l.orderRepository.Create(ctx, order); err != nil {
			return err
		}
		err := l.sendNotification(ctx, order)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (l *lomsService) sendNotification(ctx context.Context, order *entity.Order) error {
	key := strconv.FormatInt(order.ID, 10) + "_" + string(order.Status)
	body := &port.Notification{
		OrderID: order.ID,
		UserID:  order.UserID,
		Status:  port.FromOrderStatus(order.Status),
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return l.outboxRepository.SendMessage(ctx, key, entity.KindNotification, jsonBody)
}

func (l *lomsService) Get(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := l.orderRepository.Get(ctx, id)
	if err != nil {
		return nil, errors.Join(xerrors.ErrOrderNotFound, err)
	}
	return order, nil
}

func (l *lomsService) Pay(ctx context.Context, id int64) (*entity.Order, error) {
	return l.UpdateStatus(ctx, id, entity.StatusPaid)
}

func (l *lomsService) Cancel(ctx context.Context, id int64) (*entity.Order, error) {
	var order *entity.Order
	var err error
	err = l.transactor.WithTx(ctx, func(ctx context.Context) error {
		order, err = l.UpdateStatus(ctx, id, entity.StatusCancelled)
		if err != nil {
			return err
		}

		for _, item := range order.Items {
			if err = l.stocksRepository.Release(ctx, item.Sku, item.Amount); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (l *lomsService) UpdateStatus(ctx context.Context, id int64, status entity.OrderStatus) (*entity.Order, error) {
	var order *entity.Order
	var err error
	err = l.transactor.WithTx(ctx, func(ctx context.Context) error {
		order, err = l.orderRepository.GetForUpdate(ctx, id)
		if err != nil {
			return errors.Join(xerrors.ErrOrderNotFound, err)
		}

		if order.Status != entity.StatusAwaitingPayment {
			return xerrors.ErrInvalidStatus
		}

		err = l.orderRepository.UpdateStatus(ctx, id, status)
		return err
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (l *lomsService) NotificationHandler(ctx context.Context, data []byte) error {
	var notification port.Notification
	if err := json.Unmarshal(data, &notification); err != nil {
		return err
	}

	return l.notificationClient.SendNotification(
		ctx,
		notification.UserID,
		notification.OrderID,
		notification.Status,
	)
}
