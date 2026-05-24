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

func (s *stocksClient) GetStock(ctx context.Context, sku uint32) (uint64, error) {
	response, err := s.client.GetStock(ctx, &grpcstocks.GetStockRequest{Sku: sku})
	if err != nil {
		return 0, err
	}
	return response.GetCount(), nil
}
