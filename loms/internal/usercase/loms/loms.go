package loms

import (
	"context"
	"errors"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

type (
	orderRepository interface {
		Create(ctx context.Context, order *entity.Order) error
		Get(ctx context.Context, id int64) (*entity.Order, error)
		UpdateStatus(ctx context.Context, id int64, status entity.OrderStatus) error
	}

	stocksRepository interface {
		Get(ctx context.Context, sku uint32) (uint64, error)
		Set(ctx context.Context, sku uint32, count uint64) error
		Reserve(ctx context.Context, sku uint32, count uint32) error
		Release(ctx context.Context, sku uint32, count uint32) error
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

type lomsService struct {
	orderRepository  orderRepository
	stocksRepository stocksRepository
	transactor       transactor

	nextId int64
}

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
	transactor transactor,
) *lomsService {
	return &lomsService{
		orderRepository:  orderRepository,
		stocksRepository: stocksRepository,
		nextId:           0,
		transactor:       transactor,
	}
}

func (l *lomsService) Create(ctx context.Context, userId int64, items []*entity.Item) (*entity.Order, error) {
	l.nextId++
	curTime := time.Now()
	order := &entity.Order{
		ID:        l.nextId,
		UserID:    userId,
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
		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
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
	order, err := l.UpdateStatus(ctx, id, entity.StatusCancelled)
	if err != nil {
		return nil, err
	}

	err = l.transactor.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range order.Items {
			if err := l.stocksRepository.Release(ctx, item.Sku, item.Amount); err != nil {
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
	order, err := l.Get(ctx, id)
	if err != nil {
		return nil, errors.Join(xerrors.ErrOrderNotFound, err)
	}

	if order.Status != entity.StatusAwaitingPayment {
		return nil, xerrors.ErrInvalidStatus
	}

	err = l.transactor.WithTx(ctx, func(ctx context.Context) error {
		err := l.orderRepository.UpdateStatus(ctx, id, status)
		return err
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}
