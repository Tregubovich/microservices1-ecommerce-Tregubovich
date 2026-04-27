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

func (p *productClient) GetProduct(ctx context.Context, request *grpcproduct.GetProductRequest) (*grpcproduct.GetProductResponse, error) {
	return p.client.GetProduct(ctx, request)
}
