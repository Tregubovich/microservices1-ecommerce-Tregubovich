package entity

import (
	"time"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors"
)

type OrderStatus string

const (
	StatusNew             OrderStatus = "new"
	StatusAwaitingPayment OrderStatus = "awaiting_payment"
	StatusFailed          OrderStatus = "failed"
	StatusPaid            OrderStatus = "paid"
	StatusCancelled       OrderStatus = "cancelled"
)

type Item struct {
	Sku   uint32
	Count uint32
}

type Order struct {
	id        int64
	userId    int64
	status    OrderStatus
	createdAt time.Time
	updatedAt time.Time
	items     []*Item
}

func NewOrder(id int64, userId int64, items []*Item) *Order {
	return &Order{
		id:        id,
		userId:    userId,
		status:    StatusAwaitingPayment,
		createdAt: time.Now(),
		updatedAt: time.Now(),
		items:     items,
	}
}

func (o *Order) ID() int64 {
	return o.id
}

func (o *Order) UserID() int64 {
	return o.userId
}

func (o *Order) Status() OrderStatus {
	return o.status
}

func (o *Order) CreatedAt() time.Time {
	return o.createdAt
}

func (o *Order) UpdatedAt() time.Time {
	return o.updatedAt
}

func (o *Order) Items() []*Item {
	return o.items
}

func (o *Order) UpdateStatus(status OrderStatus) error {
	if status != StatusNew && status != StatusAwaitingPayment && status != StatusFailed && status != StatusPaid && status != StatusCancelled {
		return xerrors.ErrInvalidStatus
	}
	o.status = status
	o.updatedAt = time.Now()
	return nil
}
