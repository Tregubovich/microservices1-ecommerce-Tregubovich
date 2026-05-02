package stocks

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

//go:generate mockgen -source=stocks.go -destination=mocks/stocks_mock.go -package=mocks
type (
	stocksRepository interface {
		Get(ctx context.Context, sku uint32) (uint64, error)
		Set(ctx context.Context, sku uint32, amount uint64) error
	}

	productRepository interface {
		Get(ctx context.Context, sku uint32) (*entity.Product, error)
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

type stocksService struct {
	stocksRepository  stocksRepository
	productRepository productRepository
	transactor        transactor
}

func NewStocksService(
	stocksRepository stocksRepository,
	productRepository productRepository,
	transactor transactor,
) *stocksService {
	return &stocksService{
		stocksRepository:  stocksRepository,
		productRepository: productRepository,
		transactor:        transactor,
	}
}

func (s *stocksService) GetStock(ctx context.Context, sku uint32) (uint64, error) {
	count, err := s.stocksRepository.Get(ctx, sku)
	if err != nil {
		return 0, errors.Join(xerrors.ErrProductNotFound, err)
	}
	return count, nil
}

func (s *stocksService) SetStock(ctx context.Context, sku uint32, count uint64) error {
	if _, err := s.productRepository.Get(ctx, sku); err != nil {
		return errors.Join(xerrors.ErrProductNotFound, err)
	}
	return s.transactor.WithTx(ctx, func(ctx context.Context) error {
		return s.stocksRepository.Set(ctx, sku, count)
	})
}
