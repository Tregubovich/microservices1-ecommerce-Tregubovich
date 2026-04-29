package entity

import xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"

type Cart struct {
	products map[uint32]*Item
}

func NewCart(list []*Item) *Cart {
	products := make(map[uint32]*Item)
	for _, item := range list {
		products[item.Sku] = item
	}
	return &Cart{
		products: products,
	}
}

func (c *Cart) AddItem(newItem *Item) error {
	item, ok := c.products[newItem.Sku]
	if !ok {
		c.products[newItem.Sku] = newItem
		return nil
	}
	if newItem.Name != item.Name || newItem.Price != item.Price {
		return xerrors.ErrSameSku
	}
	item.Amount += newItem.Amount
	return nil
}

func (c *Cart) RemoveItem(sku uint32) {
	delete(c.products, sku)
}

func (c *Cart) In(sku uint32) bool {
	_, ok := c.products[sku]
	return ok
}

func (c *Cart) Items() []*Item {
	items := make([]*Item, 0, len(c.products))
	for _, item := range c.products {
		items = append(items, item)
	}
	return items
}
