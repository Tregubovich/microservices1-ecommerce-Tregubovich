package stocks

import (
	"context"
	"testing"

	stocksMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/stocks/mocks"
	"go.uber.org/mock/gomock"
)

type Mocks struct {
	stocksRepository  *stocksMocks.MockstocksRepository
	productRepository *stocksMocks.MockproductRepository
	transactor        *stocksMocks.Mocktransactor
}

func createStocksService(t *testing.T) (*stocksService, *Mocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	stocksRepositoryMock := stocksMocks.NewMockstocksRepository(ctrl)
	productRepositoryMock := stocksMocks.NewMockproductRepository(ctrl)
	transactorMock := stocksMocks.NewMocktransactor(ctrl)

	mocks := &Mocks{
		stocksRepository:  stocksRepositoryMock,
		productRepository: productRepositoryMock,
		transactor:        transactorMock,
	}

	mocks.transactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
			return f(ctx)
		}).
		AnyTimes()

	service := NewStocksService(stocksRepositoryMock, productRepositoryMock, transactorMock)
	return service, mocks
}
