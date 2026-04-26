package stocks

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
)

type (
	stocksRepository interface {
		Get(ctx context.Context, sku int) (int, error)
		Set(ctx context.Context, sku int, count int) error
	}

	productRepository interface {
		Create(ctx context.Context, product *entity.Product) (int, error)
		Get(ctx context.Context, sku int) (*entity.Product, error)
	}
)

type stocksService struct {
	stocksRepository  stocksRepository
	productRepository productRepository
}

func NewStocksService(stocksRepository stocksRepository, productRepository productRepository) *stocksService {
	return &stocksService{
		stocksRepository:  stocksRepository,
		productRepository: productRepository,
	}
}

func (s *stocksService) GetStock(ctx context.Context, sku int) (int, error) {
	count, err := s.stocksRepository.Get(ctx, sku)
	if err != nil {
		return 0, xerrors.ErrProductNotFound
	}
	return count, nil
}

func (s *stocksService) SetStock(ctx context.Context, sku int, count int) error {
	if _, err := s.productRepository.Get(ctx, sku); err != nil {
		return xerrors.ErrProductNotFound
	}
	return s.stocksRepository.Set(ctx, sku, count)
}
