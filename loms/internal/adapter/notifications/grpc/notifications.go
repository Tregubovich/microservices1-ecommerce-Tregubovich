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

func (n *notificationsClient) SendNotification(ctx context.Context, notification port.Notification) error {
	_, err := n.client.SendNotification(ctx, &notifications.SendNotificationRequest{
		UserId:  notification.UserID,
		OrderId: notification.OrderID,
		Status:  FromOrderStatus(notification.Status),
	})

	return err
}
