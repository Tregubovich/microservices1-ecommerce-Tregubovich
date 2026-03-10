package item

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

type itemService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewItemService() *itemService {
	return &itemService{}
}
