package errors

import "errors"

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderAlreadyExists = errors.New("order already exists")
	ErrInvalidStatus      = errors.New("invalid order status for operation")
	ErrProductNotFound    = errors.New("product not found")
	ErrSkuAlreadyInUse    = errors.New("sku already in use")
	ErrInsufficientStock  = errors.New("insufficient stock")
)
