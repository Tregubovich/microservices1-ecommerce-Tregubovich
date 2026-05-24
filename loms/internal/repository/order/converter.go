package order

import (
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order/sqlc"
)

func toSQLCStatus(status entity.OrderStatus) sqlc.LomsOrderStatus {
	switch status {
	case entity.StatusNew:
		return sqlc.LomsOrderStatusNew
	case entity.StatusAwaitingPayment:
		return sqlc.LomsOrderStatusAwaitingpayment
	case entity.StatusFailed:
		return sqlc.LomsOrderStatusFailed
	case entity.StatusPaid:
		return sqlc.LomsOrderStatusPaid
	case entity.StatusCancelled:
		return sqlc.LomsOrderStatusCancelled
	default:
		return sqlc.LomsOrderStatusNew
	}
}

func fromSQLCStatus(status sqlc.LomsOrderStatus) entity.OrderStatus {
	switch status {
	case sqlc.LomsOrderStatusNew:
		return entity.StatusNew
	case sqlc.LomsOrderStatusAwaitingpayment:
		return entity.StatusAwaitingPayment
	case sqlc.LomsOrderStatusFailed:
		return entity.StatusFailed
	case sqlc.LomsOrderStatusPaid:
		return entity.StatusPaid
	case sqlc.LomsOrderStatusCancelled:
		return entity.StatusCancelled
	default:
		return entity.StatusNew
	}
}
