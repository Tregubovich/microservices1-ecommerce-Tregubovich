package product

type (
	productService interface {
		// TODO
	}
)

type productServer struct {
	productService productService
}

func NewProductServer(productService productService) *productServer {
	return &productServer{
		productService: productService,
	}
}
