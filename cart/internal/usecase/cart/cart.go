package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
)

type (
	cartRepository interface {
		Add(ctx context.Context, userId int64, item *entity.Item) error
		Delete(ctx context.Context, userId int64, sku uint32) error
		ListItems(ctx context.Context, userId int64) ([]*entity.Item, error)
	}

	stocksClient interface {
		GetStock(ctx context.Context, request *stocks.GetStockRequest) (*stocks.GetStockResponse, error)
	}

	productClient interface {
		GetProduct(ctx context.Context, request *product.GetProductRequest) (*product.GetProductResponse, error)
	}

	lomsClient interface {
		CreateOrder(ctx context.Context, request *loms.CreateOrderRequest) (*loms.CreateOrderResponse, error)
	}

	transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

type cartService struct {
	cartRepository cartRepository
	stocksClient   stocksClient
	productClient  productClient
	lomsClient     lomsClient
	transactor     transactor
}

func NewCartService(
	repository cartRepository,
	stocks stocksClient,
	product productClient,
	loms lomsClient,
	transactor transactor,
) *cartService {
	return &cartService{
		cartRepository: repository,
		stocksClient:   stocks,
		productClient:  product,
		lomsClient:     loms,
		transactor:     transactor,
	}
}

func (c *cartService) AddItem(ctx context.Context, userId int64, sku uint32, count uint32) error {
	product, err := c.productClient.GetProduct(ctx, &product.GetProductRequest{Sku: sku})
	if err != nil {
		return xerrors.ErrProductNotFound
	}
	available, err := c.stocksClient.GetStock(ctx, &stocks.GetStockRequest{Sku: sku})
	if err != nil {
		return xerrors.ErrProductNotFound
	}
	if available.GetCount() < uint64(count) {
		return xerrors.ErrInsufficientStock
	}
	err = c.transactor.WithTx(ctx, func(ctx context.Context) error {
		err = c.cartRepository.Add(ctx, userId, &entity.Item{
			Sku:    sku,
			Amount: count,
			Name:   product.Name,
			Price:  product.Price,
		})
		return nil
	})
	return err
}

func (c *cartService) CheckoutCart(ctx context.Context, userId int64) (int64, error) {
	list, err := c.ListCart(ctx, userId)
	if err != nil {
		return 0, err
	}
	portList := make([]*loms.Item, 0, len(list))
	for _, item := range list {
		portList = append(portList, &loms.Item{
			Sku:   item.Sku,
			Count: item.Amount,
		})
	}
	var order *loms.CreateOrderResponse
	err = c.transactor.WithTx(ctx, func(ctx context.Context) error {
		order, err = c.lomsClient.CreateOrder(ctx, &loms.CreateOrderRequest{UserId: userId, Items: portList})
		if err != nil {
			return err
		}
		if err := c.ClearCart(ctx, userId); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return order.OrderId, nil
}

func (c *cartService) ClearCart(ctx context.Context, userId int64) error {
	list, err := c.ListCart(ctx, userId)
	if err != nil {
		return err
	}
	err = c.transactor.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range list {
			if err := c.DeleteItem(ctx, userId, item.Sku); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

func (c *cartService) DeleteItem(ctx context.Context, userId int64, sku uint32) error {
	if _, err := c.productClient.GetProduct(ctx, &product.GetProductRequest{Sku: uint32(sku)}); err != nil {
		return xerrors.ErrProductNotFound
	}
	err := c.transactor.WithTx(ctx, func(ctx context.Context) error {
		err := c.cartRepository.Delete(ctx, userId, sku)
		if err != nil {
			return err
		}
		return nil
	})
	return err
}

func (c *cartService) ListCart(ctx context.Context, userId int64) ([]*entity.Item, error) {
	list, err := c.cartRepository.ListItems(ctx, userId)
	if err != nil {
		return nil, err
	}
	return list, nil
}
