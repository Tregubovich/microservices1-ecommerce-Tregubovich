package grpc

import (
	"context"

	grpcproduct "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"google.golang.org/grpc"
)

type productClient struct {
	client grpcproduct.ProductServiceClient
}

func NewProductClient(connection *grpc.ClientConn) *productClient {
	return &productClient{
		client: grpcproduct.NewProductServiceClient(connection),
	}
}

func (p *productClient) GetProduct(ctx context.Context, sku uint32) (string, uint32, error) {
	response, err := p.client.GetProduct(ctx, &grpcproduct.GetProductRequest{
		Sku: sku,
	})
	if err != nil {
		return "", 0, err
	}
	return response.GetName(), response.GetPrice(), nil
}
