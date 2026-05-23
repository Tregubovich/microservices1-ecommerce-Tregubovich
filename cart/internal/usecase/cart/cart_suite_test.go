package cart

import (
	"context"
	"testing"

	cartMocks "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart/mocks"
	"go.uber.org/mock/gomock"
)

type Mocks struct {
	cartRepository *cartMocks.MockcartRepository
	lomsClient     *cartMocks.MocklomsClient
	transactor     *cartMocks.Mocktransactor
}

func setup(t *testing.T) (*cartService, *Mocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	cartRepositoryMock := cartMocks.NewMockcartRepository(ctrl)
	lomsClientMock := cartMocks.NewMocklomsClient(ctrl)
	transactorMock := cartMocks.NewMocktransactor(ctrl)

	mocks := &Mocks{
		cartRepository: cartRepositoryMock,
		lomsClient:     lomsClientMock,
		transactor:     transactorMock,
	}

	transactorMock.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
			return f(ctx)
		}).
		AnyTimes()

	service := NewCartService(cartRepositoryMock, lomsClientMock, transactorMock)
	return service, mocks
}
