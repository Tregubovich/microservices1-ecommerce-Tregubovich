package grpc

import (
	"context"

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

func (l *lomsClinet) CreateOrder(ctx context.Context, request *grpcloms.CreateOrderRequest) (*grpcloms.CreateOrderResponse, error) {
	return l.client.CreateOrder(ctx, request)
}
