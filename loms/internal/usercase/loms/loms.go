package loms

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/loms"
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
	order := entity.NewOrder(l.total, userId, items)
	l.total++
	for _, item := range items {
		if err := l.stocksRepository.Reserve(ctx, item.Sku, item.Count); err != nil {
			return nil, xerrors.ErrInsufficientStock
		}
	}

	if err := l.orderRepository.Create(ctx, order); err != nil {
		return nil, err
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
