package cart

import (
	"testing"

	cartMocks "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart/mocks"
	"go.uber.org/mock/gomock"
)

func setup(t *testing.T) (*cartServer, *cartMocks.MockService) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	service := cartMocks.NewMockService(ctrl)
	server := NewCartServer(service)

	return server, service
}
