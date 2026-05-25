package loms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInvalidStatus     = errors.New("invalid order status for operation")
	ErrInsufficientStock = errors.New("insufficient stock")
)

//go:generate mockgen -source=loms.go -destination=mocks/loms_mock.go -package=mocks
type (
	orderRepository interface {
		Create(ctx context.Context, userID int64, items []*entity.Item) (*entity.Order, error)
		Get(ctx context.Context, id int64) (*entity.Order, error)
		GetForUpdate(ctx context.Context, id int64) (*entity.Order, error)
		SetStatus(ctx context.Context, id int64, status entity.OrderStatus) error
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
		SendNotification(ctx context.Context, notification port.Notification) error
	}
)
type lomsService struct {
	orderRepository    orderRepository
	stocksRepository   stocksRepository
	transactor         transactor
	outboxRepository   outboxRepository
	notificationClient notificationClient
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
	var order *entity.Order
	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range items {
			available, err := l.stocksRepository.Get(ctx, item.Sku)
			if err != nil {
				return err
			}
			if available < uint64(item.Amount) {
				return ErrInsufficientStock
			}
			if err = l.stocksRepository.Reserve(ctx, item.Sku, item.Amount); err != nil {
				if errors.Is(err, stocks.ErrInsufficientStock) {
					return ErrInsufficientStock
				}
				return err
			}
		}
		var err error
		order, err = l.orderRepository.Create(ctx, userID, items)
		if err != nil {
			return err
		}
		return l.sendNotification(ctx, order)
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (l *lomsService) Get(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := l.orderRepository.Get(ctx, id)
	if err != nil {
		return nil, errors.Join(ErrOrderNotFound, err)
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
			return ErrOrderNotFound
		}

		if !l.validateStatusChange(order.Status, status) {
			return ErrInvalidStatus
		}

		order.Status = status
		err = l.orderRepository.SetStatus(ctx, id, status)
		return err
	})
	if err != nil {
		return nil, err
	}

	err = l.sendNotification(ctx, order)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (l *lomsService) sendNotification(ctx context.Context, order *entity.Order) error {
	fmt.Println("sending notification", order)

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

func (l *lomsService) validateStatusChange(oldStatus entity.OrderStatus, newStatus entity.OrderStatus) bool {
	if oldStatus == entity.StatusAwaitingPayment && newStatus == entity.StatusPaid {
		return true
	}
	if oldStatus == entity.StatusAwaitingPayment && newStatus == entity.StatusCancelled {
		return true
	}
	return false
}

func (l *lomsService) NotificationHandler(ctx context.Context, data []byte) error {
	var notification port.Notification
	if err := json.Unmarshal(data, &notification); err != nil {
		return err
	}

	return l.notificationClient.SendNotification(
		ctx,
		notification,
	)
}
