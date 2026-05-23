package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
)

func FromItemsToCart(items []*entity.Item) (uint32, []*cartv1.Item) {
	var totalPrice uint32
	for _, item := range items {
		totalPrice += item.Price * item.Amount
	}
	newItems := make([]*cartv1.Item, 0, len(items))
	for _, item := range items {
		newItems = append(newItems, &cartv1.Item{
			Sku:   item.Sku,
			Count: item.Amount,
			Name:  item.Name,
			Price: item.Price,
		})
	}
	return totalPrice, newItems
}
