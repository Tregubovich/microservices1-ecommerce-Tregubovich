package order

import (
	"context"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

//go:generate mockgen -source=sqlc/querier.go -destination=mocks/querier.go -package=mocks
type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresOrderRepository struct {
	queries sqlc.Querier
	db      DB
}

func NewPostgresOrderRepository(db DB) *postgresOrderRepository {
	return &postgresOrderRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (p *postgresOrderRepository) getQueries(ctx context.Context) sqlc.Querier {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}
	return p.queries
}

func (p *postgresOrderRepository) Create(ctx context.Context, order *entity.Order) error {
	err := p.getQueries(ctx).Create(ctx, sqlc.CreateParams{
		ID:     order.ID,
		UserID: order.UserID,
		Status: toSQLCStatus(order.Status),
	})

	if err != nil {
		return err
	}

	for _, item := range order.Items {
		err := p.getQueries(ctx).AddItem(ctx, sqlc.AddItemParams{
			OrderID: order.ID,
			Sku:     int32(item.Sku),
			Amount:  int32(item.Amount),
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *postgresOrderRepository) Get(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := p.getQueries(ctx).Get(ctx, id)
	if err != nil {
		return nil, err
	}

	items, err := p.getQueries(ctx).ListItems(ctx, id)
	if err != nil {
		return nil, err
	}
	newItems := make([]*entity.Item, len(items))
	for i, item := range items {
		newItems[i] = &entity.Item{
			Sku:    uint32(item.Sku),
			Amount: uint32(item.Amount),
		}
	}
	return &entity.Order{
		ID:        order.ID,
		UserID:    order.UserID,
		Status:    fromSQLCStatus(order.Status),
		CreatedAt: order.CreatedAt.Time,
		UpdatedAt: order.UpdatedAt.Time,
		Items:     newItems,
	}, nil
}

func (p *postgresOrderRepository) GetForUpdate(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := p.getQueries(ctx).GetForUpdate(ctx, id)
	if err != nil {
		return nil, err
	}

	items, err := p.getQueries(ctx).ListItems(ctx, id)
	if err != nil {
		return nil, err
	}
	newItems := make([]*entity.Item, len(items))
	for i, item := range items {
		newItems[i] = &entity.Item{
			Sku:    uint32(item.Sku),
			Amount: uint32(item.Amount),
		}
	}
	return &entity.Order{
		ID:        order.ID,
		UserID:    order.UserID,
		Status:    fromSQLCStatus(order.Status),
		CreatedAt: order.CreatedAt.Time,
		UpdatedAt: order.UpdatedAt.Time,
		Items:     newItems,
	}, nil
}

func (p *postgresOrderRepository) UpdateStatus(ctx context.Context, id int64, status entity.OrderStatus) error {
	return p.getQueries(ctx).UpdateStatus(ctx, sqlc.UpdateStatusParams{
		ID:     id,
		Status: toSQLCStatus(status),
		UpdatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
	})
}

func toSQLCStatus(status entity.OrderStatus) sqlc.LomsOrderStatus {
	switch status {
	case entity.StatusNew:
		return sqlc.LomsOrderStatusNew
	case entity.StatusAwaitingPayment:
		return sqlc.LomsOrderStatusAwaitingpayment
	case entity.StatusFailed:
		return sqlc.LomsOrderStatusFailed
	case entity.StatusPaid:
		return sqlc.LomsOrderStatusPaid
	case entity.StatusCancelled:
		return sqlc.LomsOrderStatusCancelled
	default:
		return sqlc.LomsOrderStatusNew
	}
}

func fromSQLCStatus(status sqlc.LomsOrderStatus) entity.OrderStatus {
	switch status {
	case sqlc.LomsOrderStatusNew:
		return entity.StatusNew
	case sqlc.LomsOrderStatusAwaitingpayment:
		return entity.StatusAwaitingPayment
	case sqlc.LomsOrderStatusFailed:
		return entity.StatusFailed
	case sqlc.LomsOrderStatusPaid:
		return entity.StatusPaid
	case sqlc.LomsOrderStatusCancelled:
		return entity.StatusCancelled
	default:
		return entity.StatusNew
	}
}
