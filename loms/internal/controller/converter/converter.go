package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToOrder(order *entity.Order) *loms.GetOrderResponse {
	response := &loms.GetOrderResponse{
		Status:    FromOrderStatus(order.Status),
		UserId:    order.UserID,
		Items:     FromItems(order.Items),
		CreatedAt: timestamppb.New(order.CreatedAt),
		UpdatedAt: timestamppb.New(order.UpdatedAt),
	}
	return response
}

func FromOrderStatus(status entity.OrderStatus) loms.OrderStatus {
	switch status {
	case entity.StatusNew:
		return loms.OrderStatus_ORDER_STATUS_NEW
	case entity.StatusAwaitingPayment:
		return loms.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT
	case entity.StatusFailed:
		return loms.OrderStatus_ORDER_STATUS_FAILED
	case entity.StatusPaid:
		return loms.OrderStatus_ORDER_STATUS_PAID
	case entity.StatusCancelled:
		return loms.OrderStatus_ORDER_STATUS_CANCELLED
	default:
		return loms.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}

func ToItems(items []*loms.Item) []*entity.Item {
	newItems := make([]*entity.Item, len(items))
	for i, item := range items {
		newItems[i] = &entity.Item{
			Sku:    item.GetSku(),
			Amount: item.GetCount(),
		}
	}
	return newItems
}

func FromItems(items []*entity.Item) []*loms.Item {
	newItems := make([]*loms.Item, len(items))
	for i, item := range items {
		newItems[i] = &loms.Item{
			Sku:   item.Sku,
			Count: item.Amount,
		}
	}
	return newItems
}
