package cart

import (
	"testing"

	cartMocks "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart/mocks"
	"go.uber.org/mock/gomock"
)

func setup(t *testing.T) (*cartServer, *cartMocks.MockItemService, *cartMocks.MockService) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	itemService := cartMocks.NewMockItemService(ctrl)
	cartService := cartMocks.NewMockService(ctrl)
	server := NewCartServer(itemService, cartService)

	return server, itemService, cartService
}
