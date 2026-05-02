package product

import (
	"context"
	"testing"

	productMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/product/mocks"
	"go.uber.org/mock/gomock"
)

type Mocks struct {
	productRepository *productMocks.MockproductRepository
	transactor        *productMocks.Mocktransactor
}

func createProductService(t *testing.T) (*productService, *Mocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	productRepositoryMock := productMocks.NewMockproductRepository(ctrl)
	transactorMock := productMocks.NewMocktransactor(ctrl)

	mocks := &Mocks{
		productRepository: productRepositoryMock,
		transactor:        transactorMock,
	}

	mocks.transactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
			return f(ctx)
		}).
		AnyTimes()

	service := NewProductService(productRepositoryMock, transactorMock)
	return service, mocks
}
