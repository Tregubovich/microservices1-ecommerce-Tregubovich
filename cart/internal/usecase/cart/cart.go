package cart

type (
	cartRepository interface {
		// TODO
	}

	productClient interface {
		// TODO
	}

	lomsClient interface {
		// TODO
	}
)

type cartService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewCartService() *cartService {
	return &cartService{}
}
