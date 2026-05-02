package notifications

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type notificationsService interface {
	Send(ctx context.Context, payload *entity.CallbackPayload) error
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
	payload := &entity.CallbackPayload{
		UserID:  request.GetUserId(),
		OrderID: request.GetOrderId(),
		Status:  string(request.GetStatus()),
	}
	err := n.service.Send(ctx, payload)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
