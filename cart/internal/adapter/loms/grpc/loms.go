package grpc

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	grpcloms "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"google.golang.org/grpc"
)

type lomsClinet struct {
	client grpcloms.LomsClient
}

func NewLOMSClient(connection *grpc.ClientConn) *lomsClinet {
	return &lomsClinet{
		client: grpcloms.NewLomsClient(connection),
	}
}

func (l *lomsClinet) CreateOrder(
	ctx context.Context,
	userID int64,
	items []*port.Item,
) (int64, error) {
	response, err := l.client.CreateOrder(ctx, &grpcloms.CreateOrderRequest{
		UserId: userID,
		Items:  FromItems(items),
	})
	if err != nil {
		return 0, err
	}
	return response.GetOrderId(), nil
}
