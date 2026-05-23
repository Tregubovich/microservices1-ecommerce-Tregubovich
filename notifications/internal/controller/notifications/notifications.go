package notifications

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type notificationsService interface {
	Send(ctx context.Context, userID int64, orderID int64, status entity.OrderStatus) error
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
	err := n.service.Send(ctx, request.GetUserId(), request.GetOrderId(), converter.ToOrderStatus(request.GetStatus()))
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
