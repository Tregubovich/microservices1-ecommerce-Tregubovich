package usecase

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
)

type (
	Sender interface {
		Send(ctx context.Context, payload *port.CallbackPayload) error
	}
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type notificationService struct {
	cfg    *config.Config
	sender Sender
}

func NewNotificationService(cfg *config.Config, sender Sender) *notificationService {
	return &notificationService{
		cfg:    cfg,
		sender: sender,
	}
}

func (n *notificationService) Send(ctx context.Context, userID int64, orderID int64, status entity.OrderStatus) error {
	err := n.sender.Send(ctx, &port.CallbackPayload{
		UserID:  userID,
		OrderID: orderID,
		Status:  port.FromOrderStatus(status),
	})
	return err
}
