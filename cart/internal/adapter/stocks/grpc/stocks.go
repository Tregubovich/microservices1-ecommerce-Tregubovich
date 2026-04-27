package grpc

import (
	"context"

	grpcstocks "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"google.golang.org/grpc"
)

type stocksClient struct {
	client grpcstocks.StocksClient
}

func NewStocksClient(connection *grpc.ClientConn) *stocksClient {
	return &stocksClient{
		client: grpcstocks.NewStocksClient(connection),
	}
}

func (s *stocksClient) GetStock(ctx context.Context, request *grpcstocks.GetStockRequest) (*grpcstocks.GetStockResponse, error) {
	return s.client.GetStock(ctx, request)
}
