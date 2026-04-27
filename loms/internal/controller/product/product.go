package product

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	productv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate mockgen -source=product.go -destination=mocks/product_mock.go -package=mocks
type (
	productService interface {
		CreateProduct(ctx context.Context, name string, price uint32) (uint32, error)
		GetProduct(ctx context.Context, sku uint32) (*entity.Product, error)
	}
)

type productServer struct {
	productService productService
}

func NewProductServer(productService productService) *productServer {
	return &productServer{
		productService: productService,
	}
}

func (p productServer) CreateProduct(ctx context.Context, request *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	sku, err := p.productService.CreateProduct(ctx, request.GetName(), request.GetPrice())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &productv1.CreateProductResponse{Sku: sku}, nil
}

func (p productServer) GetProduct(ctx context.Context, request *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	result, err := p.productService.GetProduct(ctx, request.GetSku())
	if err != nil {
		if errors.Is(err, xerrors.ErrProductNotFound) {
			return nil, status.Errorf(codes.NotFound, "product not found")
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &productv1.GetProductResponse{Name: result.Name, Price: uint32(result.Price)}, nil
}
