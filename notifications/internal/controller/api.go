package controller

import (
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
)

type API struct {
	notifications.NotificationsServer
}

func New(
	notificationsServer notifications.NotificationsServer,
) *API {
	return &API{
		NotificationsServer: notificationsServer,
	}
}
