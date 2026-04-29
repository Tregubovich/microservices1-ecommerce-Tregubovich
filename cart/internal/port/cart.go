package port

import (
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

type Item struct {
	Sku   uint32
	Count uint32
	Name  string
	Price uint32
}

func FromItems(items []*entity.Item) []*Item {
	portList := make([]*Item, 0, len(items))
	for _, item := range items {
		portList = append(portList, &Item{
			Sku:   uint32(item.Sku),
			Count: uint32(item.Amount),
			Name:  item.Name,
			Price: uint32(item.Price),
		})
	}
	return portList
}

type OrderStatus string

const (
	StatusNew             OrderStatus = "new"
	StatusAwaitingPayment OrderStatus = "awaiting_payment"
	StatusFailed          OrderStatus = "failed"
	StatusPaid            OrderStatus = "paid"
	StatusCancelled       OrderStatus = "cancelled"
)

type Order struct {
	Id        int
	UserId    int
	Status    OrderStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	Items     []*Item
}
