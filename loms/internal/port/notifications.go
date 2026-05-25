package port

import "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"

type Notification struct {
	OrderID int64       `json:"order_id"`
	UserID  int64       `json:"user_id"`
	Status  OrderStatus `json:"status"`
}

type OrderStatus string

const (
	OrderStatusUnspecified     OrderStatus = "unspecified"
	OrderStatusNew             OrderStatus = "new"
	OrderStatusAwaitingPayment OrderStatus = "awaiting_payment"
	OrderStatusFailed          OrderStatus = "failed"
	OrderStatusPaid            OrderStatus = "paid"
	OrderStatusCancelled       OrderStatus = "cancelled"
)

func FromOrderStatus(orderStatus entity.OrderStatus) OrderStatus {
	switch orderStatus {
	case entity.StatusNew:
		return OrderStatusNew
	case entity.StatusAwaitingPayment:
		return OrderStatusAwaitingPayment
	case entity.StatusFailed:
		return OrderStatusFailed
	case entity.StatusPaid:
		return OrderStatusPaid
	case entity.StatusCancelled:
		return OrderStatusCancelled
	default:
		return OrderStatusUnspecified
	}
}
