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

	nextID int64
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

func (p *postgresOrderRepository) Create(ctx context.Context, userID int64, items []*entity.Item) (*entity.Order, error) {
	p.nextID++
	curTime := time.Now()
	order := &entity.Order{
		ID:        p.nextID,
		UserID:    userID,
		Status:    entity.StatusAwaitingPayment,
		CreatedAt: curTime,
		UpdatedAt: curTime,
		Items:     items,
	}
	err := p.getQueries(ctx).Create(ctx, sqlc.CreateParams{
		ID:     order.ID,
		UserID: order.UserID,
		Status: toSQLCStatus(entity.StatusAwaitingPayment),
	})

	if err != nil {
		return order, err
	}

	for _, item := range order.Items {
		err := p.getQueries(ctx).AddItem(ctx, sqlc.AddItemParams{
			OrderID: order.ID,
			Sku:     int32(item.Sku),
			Amount:  int32(item.Amount),
		})
		if err != nil {
			return nil, err
		}
	}

	return order, nil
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

func (p *postgresOrderRepository) SetStatus(ctx context.Context, id int64, status entity.OrderStatus) error {
	return p.getQueries(ctx).UpdateStatus(ctx, sqlc.UpdateStatusParams{
		ID:     id,
		Status: toSQLCStatus(status),
		UpdatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
	})
}
