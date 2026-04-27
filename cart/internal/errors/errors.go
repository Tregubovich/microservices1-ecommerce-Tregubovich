package errors

import "errors"

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrItemNotInCart     = errors.New("item not in cart")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrSameSku           = errors.New("same sku for different products")
)
