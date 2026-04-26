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

func NewItemService(repository cartRepository, client productClient, loms lomsClient) *itemService {
	return &itemService{
		cartRepository: repository,
		productClient:  client,
		lomsClient:     loms,
	}
}
