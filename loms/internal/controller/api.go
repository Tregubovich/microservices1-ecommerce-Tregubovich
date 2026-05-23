package controller

import (
	lomssrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockssrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
)

type API struct {
	lomssrv.UnimplementedLomsServer
	productsrv.UnimplementedProductServiceServer
	stockssrv.UnimplementedStocksServer

	LomsServer     lomssrv.LomsServer
	ProductsServer productsrv.ProductServiceServer
	StocksServer   stockssrv.StocksServer
}

func New(
	lomsServer lomssrv.LomsServer,
	productServer productsrv.ProductServiceServer,
	stocksServer stockssrv.StocksServer,
) *API {
	return &API{
		LomsServer:     lomsServer,
		ProductsServer: productServer,
		StocksServer:   stocksServer,
	}
}
