package port

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

type Item struct {
	Sku   uint32
	Count uint32
	Name  string
	Price uint32
}

func FromItems(items []*entity.Item) []*Item {
	newList := make([]*Item, 0, len(items))
	for _, item := range items {
		newList = append(newList, &Item{
			Sku:   item.Sku,
			Count: item.Amount,
			Name:  item.Name,
			Price: item.Price,
		})
	}
	return newList
}
