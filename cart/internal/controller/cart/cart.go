package cart

// TODO: mocks

type (
	ItemService interface {
		// TODO
	}

	CartService interface {
		// TODO
	}
)

type cartServer struct {
	itemService ItemService
	cartService CartService
}

func NewCartServer(
	itemService ItemService,
	cartService CartService,
) *cartServer {
	return &cartServer{
		itemService: itemService,
		cartService: cartService,
	}
}
