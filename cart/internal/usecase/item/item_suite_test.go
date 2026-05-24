package item

import (
	"testing"

	itemMocks "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item/mocks"
	"go.uber.org/mock/gomock"
)

type Mocks struct {
	cartRepository *itemMocks.MockcartRepository
	stocksClient   *itemMocks.MockstocksClient
	productClient  *itemMocks.MockproductClient
}

func setup(t *testing.T) (*itemService, *Mocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	cartRepositoryMock := itemMocks.NewMockcartRepository(ctrl)
	stocksRepositoryMock := itemMocks.NewMockstocksClient(ctrl)
	productClientMock := itemMocks.NewMockproductClient(ctrl)

	mocks := &Mocks{
		cartRepository: cartRepositoryMock,
		stocksClient:   stocksRepositoryMock,
		productClient:  productClientMock,
	}

	service := NewItemService(cartRepositoryMock, stocksRepositoryMock, productClientMock)
	return service, mocks
}
