package usecase

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
)

type (
	Sender interface {
		Send(ctx context.Context, payload *port.CallbackPayload) error
	}
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type restNotifier struct {
	cfg    *config.Config
	sender Sender
}

func NewRestNotifier(cfg *config.Config, sender Sender) *restNotifier {
	return &restNotifier{
		cfg:    cfg,
		sender: sender,
	}
}

func (n *restNotifier) Send(ctx context.Context, userID int64, orderID int64, status string) error {
	err := n.sender.Send(ctx, &port.CallbackPayload{
		UserID:  userID,
		OrderID: orderID,
		Status:  status,
	})
	return err
}
