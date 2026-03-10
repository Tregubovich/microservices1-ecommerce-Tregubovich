package loms

import (
	"errors"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidStatus     = errors.New("invalid order status for operation")
)

type (
	orderRepository interface {
		// TODO
	}

	stocksRepository interface {
		// TODO
	}
)

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
) *lomsService {
	return &lomsService{
		orderRepository:  orderRepository,
		stocksRepository: stocksRepository,
	}
}

type lomsService struct {
	orderRepository  orderRepository
	stocksRepository stocksRepository
}
