package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
)

// func ToOrderStatus() entity.OrderStatus {
//
// }

func FromOrderStatus(status entity.OrderStatus) loms.OrderStatus {
	var st loms.OrderStatus
	switch status {
	case entity.StatusNew:
		st = loms.OrderStatus_ORDER_STATUS_NEW
	case entity.StatusAwaitingPayment:
		st = loms.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT
	case entity.StatusFailed:
		st = loms.OrderStatus_ORDER_STATUS_FAILED
	case entity.StatusPaid:
		st = loms.OrderStatus_ORDER_STATUS_PAID
	case entity.StatusCancelled:
		st = loms.OrderStatus_ORDER_STATUS_CANCELLED
	default:
		st = loms.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
	return st
}

func ToItems(items []*loms.Item) []*entity.Item {
	newItems := make([]*entity.Item, len(items))
	for i, item := range items {
		newItems[i] = &entity.Item{
			Sku:   int(item.GetSku()),
			Count: int(item.GetCount()),
		}
	}
	return newItems
}

func FromItems(items []*entity.Item) []*loms.Item {
	newItems := make([]*loms.Item, len(items))
	for i, item := range items {
		newItems[i] = &loms.Item{
			Sku:   uint32(item.Sku),
			Count: uint32(item.Count),
		}
	}
	return newItems
}
