package port

import "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"

type OrderStatus string

const (
	StatusUnspecified     OrderStatus = "unspecified"
	StatusNew             OrderStatus = "new"
	StatusAwaitingPayment OrderStatus = "awaiting_payment"
	StatusFailed          OrderStatus = "failed"
	StatusPaid            OrderStatus = "paid"
	StatusCancelled       OrderStatus = "cancelled"
)

type CallbackPayload struct {
	UserID  int64       `json:"user_id"`
	OrderID int64       `json:"order_id"`
	Status  OrderStatus `json:"status"`
}

func FromOrderStatus(status entity.OrderStatus) OrderStatus {
	switch status {
	case entity.StatusNew:
		return StatusNew
	case entity.StatusAwaitingPayment:
		return StatusAwaitingPayment
	case entity.StatusFailed:
		return StatusFailed
	case entity.StatusPaid:
		return StatusPaid
	case entity.StatusCancelled:
		return StatusCancelled
	default:
		return StatusUnspecified
	}
}
