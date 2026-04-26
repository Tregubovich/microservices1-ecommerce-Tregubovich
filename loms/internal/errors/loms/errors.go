package loms

import "errors"

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrInvalidStatus      = errors.New("invalid order status for operation")
	ErrOrderAlreadyExists = errors.New("order already exists")
)
