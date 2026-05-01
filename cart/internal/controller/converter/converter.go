package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
)

func FromItems(items []*entity.Item) []*cartv1.Item {
	newItems := make([]*cartv1.Item, 0, len(items))
	for _, item := range items {
		newItems = append(newItems, &cartv1.Item{
			Sku:   item.Sku,
			Count: item.Amount,
			Name:  item.Name,
			Price: item.Price,
		})
	}
	return newItems
}
