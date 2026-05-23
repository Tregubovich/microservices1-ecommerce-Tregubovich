package item

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

//go:generate mockgen -source=item.go -destination=mocks/item_mock.go -package=mocks
type (
	cartRepository interface {
		Add(ctx context.Context, userID int64, item *entity.Item) error
		Delete(ctx context.Context, userID int64, sku uint32) error
		Clear(ctx context.Context, userID int64) error
		ListItems(ctx context.Context, userID int64) ([]*entity.Item, error)
	}

	stocksClient interface {
		GetStock(ctx context.Context, sku uint32) (uint64, error)
	}

	productClient interface {
		GetProduct(ctx context.Context, sku uint32) (string, uint32, error)
	}
)

type itemService struct {
	cartRepository cartRepository
	stocksClient   stocksClient
	productClient  productClient
}

func NewItemService(repository cartRepository, stocks stocksClient, product productClient) *itemService {
	return &itemService{
		cartRepository: repository,
		stocksClient:   stocks,
		productClient:  product,
	}
}

func (c *itemService) AddItem(ctx context.Context, userID int64, sku uint32, count uint32) error {
	name, price, err := c.productClient.GetProduct(ctx, sku)
	if err != nil {
		return ErrProductNotFound
	}
	available, err := c.stocksClient.GetStock(ctx, sku)
	if err != nil {
		return ErrProductNotFound
	}
	if available < uint64(count) {
		return ErrInsufficientStock
	}
	err = c.cartRepository.Add(ctx, userID, &entity.Item{
		Sku:    sku,
		Amount: count,
		Name:   name,
		Price:  price,
	})
	return err
}

func (c *itemService) DeleteItem(ctx context.Context, userID int64, sku uint32) error {
	return c.cartRepository.Delete(ctx, userID, sku)
}
