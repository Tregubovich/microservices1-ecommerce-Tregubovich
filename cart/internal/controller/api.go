package controller

import (
	cartsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
)

type API struct {
	cartsrv.UnimplementedCartServer
	Server cartsrv.CartServer
}

func NewApi(server cartsrv.CartServer) *API {
	return &API{
		Server: server,
	}
}
