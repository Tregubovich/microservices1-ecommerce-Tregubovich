package loms

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
	lomsv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	lomsService interface {
		Create(ctx context.Context, userId int, items []*entity.Item) (*entity.Order, error)
		Get(ctx context.Context, id int) (*entity.Order, error)
		Pay(ctx context.Context, id int) (*entity.Order, error)
		Cancel(ctx context.Context, id int) (*entity.Order, error)
	}
)

type lomsServer struct {
	lomsService lomsService
}

func NewLomsServer(lomsService lomsService) *lomsServer {
	return &lomsServer{
		lomsService: lomsService,
	}
}

func (l *lomsServer) CreateOrder(ctx context.Context, request *lomsv1.CreateOrderRequest) (*lomsv1.CreateOrderResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	order, err := l.lomsService.Create(ctx, int(request.GetUserId()), converter.ToItems(request.GetItems()))
	if err != nil {
		if errors.Is(err, xerrors.ErrOrderNotFound) {
			return nil, status.Errorf(codes.NotFound, err.Error())
		}
		if errors.Is(err, xerrors.ErrInsufficientStock) {
			return nil, status.Errorf(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}

	return &lomsv1.CreateOrderResponse{OrderId: int64(order.ID())}, nil
}

func (l *lomsServer) GetOrder(ctx context.Context, request *lomsv1.GetOrderRequest) (*lomsv1.GetOrderResponse, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	order, err := l.lomsService.Get(ctx, int(request.GetOrderId()))
	if err != nil {
		if errors.Is(err, xerrors.ErrOrderNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	response := &lomsv1.GetOrderResponse{
		Status:    converter.FromOrderStatus(order.Status()),
		UserId:    int64(order.UserID()),
		Items:     converter.FromItems(order.Items()),
		CreatedAt: timestamppb.New(order.CreatedAt()),
		UpdatedAt: timestamppb.New(order.UpdatedAt()),
	}
	return response, nil
}

func (l *lomsServer) PayOrder(ctx context.Context, request *lomsv1.PayOrderRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	if _, err := l.lomsService.Pay(ctx, int(request.GetOrderId())); err != nil {
		if errors.Is(err, xerrors.ErrOrderNotFound) {
			return nil, status.Errorf(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (l *lomsServer) CancelOrder(ctx context.Context, request *lomsv1.CancelOrderRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}
	if _, err := l.lomsService.Cancel(ctx, int(request.GetOrderId())); err != nil {
		if errors.Is(err, xerrors.ErrOrderNotFound) {
			return nil, status.Errorf(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}
	return &emptypb.Empty{}, nil
}
