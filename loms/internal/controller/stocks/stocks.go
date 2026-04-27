package stocks

import (
	"context"
	"errors"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	stocksv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=stocks.go -destination=mocks/stocks_mock.go -package=mocks
type (
	stocksService interface {
		GetStock(ctx context.Context, sku uint32) (uint64, error)
		SetStock(ctx context.Context, sku uint32, count uint64) error
	}
)

type stocksServer struct {
	stocksService stocksService
}

func NewStocksServer(stocksService stocksService) *stocksServer {
	return &stocksServer{
		stocksService: stocksService,
	}
}

func (s *stocksServer) GetStock(ctx context.Context, request *stocksv1.GetStockRequest) (*stocksv1.GetStockResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	count, err := s.stocksService.GetStock(ctx, request.GetSku())
	if err != nil {
		if errors.Is(err, xerrors.ErrProductNotFound) {
			return nil, status.Errorf(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &stocksv1.GetStockResponse{Count: uint64(count)}, nil
}

func (s *stocksServer) SetStock(ctx context.Context, request *stocksv1.SetStockRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	err := s.stocksService.SetStock(ctx, request.GetSku(), request.GetCount())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &emptypb.Empty{}, nil
}
