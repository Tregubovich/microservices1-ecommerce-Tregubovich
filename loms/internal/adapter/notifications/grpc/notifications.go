package grpc

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/grpc"
)

type notificationsClient struct {
	client notifications.NotificationsClient
}

func NewNotificationsClient(connection *grpc.ClientConn) *notificationsClient {
	return &notificationsClient{
		client: notifications.NewNotificationsClient(connection),
	}
}

func (n *notificationsClient) SendNotification(
	ctx context.Context,
	userID int64,
	orderID int64,
	status port.OrderStatus,
) error {
	_, err := n.client.SendNotification(ctx, &notifications.SendNotificationRequest{
		UserId:  userID,
		OrderId: orderID,
		Status:  FromOrderStatus(status),
	})

	return err
}
