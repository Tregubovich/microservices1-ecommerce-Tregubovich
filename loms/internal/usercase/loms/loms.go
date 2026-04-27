package loms

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

type (
	orderRepository interface {
		Create(ctx context.Context, order *entity.Order) error
		Get(ctx context.Context, id int) (*entity.Order, error)
	}

	stocksRepository interface {
		Get(ctx context.Context, sku int) (int, error)
		Set(ctx context.Context, sku int, count int) error
		Reserve(ctx context.Context, sku int, count int) error
		Release(ctx context.Context, sku int, count int) error
	}
)

type lomsService struct {
	orderRepository  orderRepository
	stocksRepository stocksRepository
	total            int
}

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
) *lomsService {
	return &lomsService{
		orderRepository:  orderRepository,
		stocksRepository: stocksRepository,
	}
}

func (l *lomsService) Create(ctx context.Context, userId int, items []*entity.Item) (*entity.Order, error) {
	l.total++
	order := entity.NewOrder(l.total, userId, items)
	for _, item := range items {
		if err := l.stocksRepository.Reserve(ctx, item.Sku, item.Count); err != nil {
			return nil, err
		}
	}

	if err := l.orderRepository.Create(ctx, order); err != nil {
		for _, item := range items {
			if err := l.stocksRepository.Release(ctx, item.Sku, item.Count); err != nil {
				return nil, err
			}
		}
		return nil, xerrors.ErrOrderAlreadyExists
	}
	return order, nil
}

func (l *lomsService) Get(ctx context.Context, id int) (*entity.Order, error) {
	order, err := l.orderRepository.Get(ctx, id)
	if err != nil {
		return nil, xerrors.ErrOrderNotFound
	}
	return order, nil
}

func (l *lomsService) Pay(ctx context.Context, id int) (*entity.Order, error) {
	order, err := l.Get(ctx, id)
	if err != nil {
		return nil, xerrors.ErrOrderNotFound
	}
	if order.Status() != entity.StatusAwaitingPayment {
		return nil, xerrors.ErrInvalidStatus
	}
	if err := order.UpdateStatus(entity.StatusPaid); err != nil {
		return nil, xerrors.ErrInvalidStatus
	}
	return order, nil
}

func (l *lomsService) Cancel(ctx context.Context, id int) (*entity.Order, error) {
	order, err := l.Get(ctx, id)
	if err != nil {
		return nil, xerrors.ErrOrderNotFound
	}
	if order.Status() != entity.StatusAwaitingPayment {
		return nil, xerrors.ErrInvalidStatus
	}
	if err := order.UpdateStatus(entity.StatusPaid); err != nil {
		return nil, xerrors.ErrInvalidStatus
	}
	for _, item := range order.Items() {
		if err := l.stocksRepository.Release(ctx, item.Sku, item.Count); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (l *lomsService) UpdateStatus(ctx context.Context, id int, status entity.OrderStatus) (*entity.Order, error) {
	order, err := l.Get(ctx, id)
	if err != nil {
		return nil, xerrors.ErrOrderNotFound
	}
	if err := order.UpdateStatus(status); err != nil {
		return nil, xerrors.ErrInvalidStatus
	}
	return order, nil
}
