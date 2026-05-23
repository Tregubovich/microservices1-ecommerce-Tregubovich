package grpc

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
)

func FromItems(items []*port.Item) []*loms.Item {
	newList := make([]*loms.Item, 0, len(items))
	for _, item := range items {
		newList = append(newList, &loms.Item{
			Sku:   item.Sku,
			Count: item.Count,
		})
	}
	return newList
}
