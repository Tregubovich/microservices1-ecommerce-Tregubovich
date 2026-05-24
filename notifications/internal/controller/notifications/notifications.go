package notifications

import (
	"context"

	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type notificationsService interface {
	Send(ctx context.Context, userID int64, orderID int64, status string) error
}

type notificationsServer struct {
	service notificationsService
}

func NewNotificationsServer(service notificationsService) *notificationsServer {
	return &notificationsServer{
		service: service,
	}
}

func (n *notificationsServer) SendNotification(ctx context.Context, request *notifications.SendNotificationRequest) (*emptypb.Empty, error) {
	if err := request.ValidateAll(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation: %v", err)
	}

	err := n.service.Send(ctx, request.GetUserId(), request.GetOrderId(), request.GetStatus().String())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}

	return &emptypb.Empty{}, nil
}
