package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
)

func ToOrderStatus(status notifications.OrderStatus) entity.OrderStatus {
	switch status {
	case notifications.OrderStatus_ORDER_STATUS_NEW:
		return entity.StatusNew
	case notifications.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT:
		return entity.StatusAwaitingPayment
	case notifications.OrderStatus_ORDER_STATUS_FAILED:
		return entity.StatusFailed
	case notifications.OrderStatus_ORDER_STATUS_PAID:
		return entity.StatusPaid
	case notifications.OrderStatus_ORDER_STATUS_CANCELLED:
		return entity.StatusCancelled
	default:
		return entity.StatusNew
	}
}
