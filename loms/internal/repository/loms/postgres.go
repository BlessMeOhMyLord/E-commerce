package loms

import (
	"context"
	"errors"
	"fmt"
	"time"

	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	entity "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errLoms "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/loms"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/loms/sqlc"
)

type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresRepository struct {
	queries *sqlc.Queries
	db      DB
}

func NewPostgresRepository(db DB) *postgresRepository {
	return &postgresRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *postgresRepository) getQueries(ctx context.Context) *sqlc.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}

	return r.queries
}

func (r *postgresRepository) Create(ctx context.Context, userId int64, items []entity.OrderItem, time time.Time) (int64, error) {
	queries := r.getQueries(ctx)

	orderRow, err := queries.InsertOrder(ctx, sqlc.InsertOrderParams{
		UserID: userId,
		Status: sqlc.LomsOrderStatusAwaitingpayment,
	})

	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}

	for _, item := range items {
		if err = queries.InsertOrderItem(ctx, sqlc.InsertOrderItemParams{
			OrderID: orderRow.ID,
			Sku:     int32(item.Sku),
			Amount:  int32(item.Count),
		}); err != nil {
			return 0, fmt.Errorf("insert order item sku=%d: %w", item.Sku, err)
		}
	}

	return orderRow.ID, nil
}

func (r *postgresRepository) GetOrders(ctx context.Context, userId int64) ([]*entity.Order, error) {
	queries := r.getQueries(ctx)

	orderRows, err := queries.GetOrderByUserID(ctx, userId)

	if err != nil {
		return nil, fmt.Errorf("get orders by user id=%d: %w", userId, err)
	}

	orders := make([]*entity.Order, 0, len(orderRows))
	for _, orderRow := range orderRows {
		itemRows, err := queries.ListOrderItemsByOrderID(ctx, orderRow.ID)
		if err != nil {
			return nil, fmt.Errorf("list order items by order id=%d: %w", orderRow.ID, err)
		}

		items := make([]entity.OrderItem, 0, len(itemRows))
		for _, itemRow := range itemRows {
			items = append(items, entity.OrderItem{
				Sku:   uint32(itemRow.Sku),
				Count: uint32(itemRow.Amount),
			})
		}

		orders = append(orders, &entity.Order{
			Id:        orderRow.ID,
			UserId:    orderRow.UserID,
			Status:    toEntityStatus(orderRow.Status),
			Items:     items,
			CreatedAt: orderRow.CreatedAt.Time,
			UpdatedAt: orderRow.UpdatedAt.Time,
		})
	}

	return orders, nil
}

func (r *postgresRepository) GetOrder(ctx context.Context, orderId int64) (*entity.Order, error) {
	queries := r.getQueries(ctx)

	orderRow, err := queries.GetOrderByID(ctx, orderId)

	if err != nil {
		return nil, fmt.Errorf("get orders by user orderId=%d: %w", orderId, err)
	}

	itemRows, err := queries.ListOrderItemsByOrderID(ctx, orderRow.ID)
	if err != nil {
		return nil, fmt.Errorf("list order items by order id=%d: %w", orderRow.ID, err)
	}

	items := make([]entity.OrderItem, 0, len(itemRows))
	for _, itemRow := range itemRows {
		items = append(items, entity.OrderItem{
			Sku:   uint32(itemRow.Sku),
			Count: uint32(itemRow.Amount),
		})
	}

	return &entity.Order{
		Id:        orderRow.ID,
		UserId:    orderRow.UserID,
		Status:    toEntityStatus(orderRow.Status),
		Items:     items,
		CreatedAt: orderRow.CreatedAt.Time,
		UpdatedAt: orderRow.UpdatedAt.Time,
	}, nil
}

func (r *postgresRepository) UpdateStatus(ctx context.Context, orderId int64, newStatus entity.OrderStatus) error {
	queries := r.getQueries(ctx)

	_, err := queries.GetOrderByID(ctx, orderId)
	if errors.Is(err, pgx.ErrNoRows) {
		return errLoms.ErrOrderNotFound
	}
	if err != nil {
		return fmt.Errorf("get order by id=%d: %w", orderId, err)
	}

	if err = queries.SetOrderStatus(ctx, sqlc.SetOrderStatusParams{
		Status: toSQLCStatus(newStatus),
		UpdatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
		ID: orderId,
	}); err != nil {
		return fmt.Errorf("set order status id=%d: %w", orderId, err)
	}

	return nil
}

func toSQLCStatus(status entity.OrderStatus) sqlc.LomsOrderStatus {
	switch status {
	case entity.ORDER_STATUS_NEW:
		return sqlc.LomsOrderStatusNew
	case entity.ORDER_STATUS_AWAITING_PAYMENT:
		return sqlc.LomsOrderStatusAwaitingpayment
	case entity.ORDER_STATUS_AWAITING_FAILED:
		return sqlc.LomsOrderStatusFailed
	case entity.ORDER_STATUS_AWAITING_PAYED:
		return sqlc.LomsOrderStatusPaid
	case entity.ORDER_STATUS_AWAITING_CANCELLED:
		return sqlc.LomsOrderStatusCancelled
	default:
		return sqlc.LomsOrderStatusNew
	}
}

func toEntityStatus(status sqlc.LomsOrderStatus) entity.OrderStatus {
	switch status {
	case sqlc.LomsOrderStatusNew:
		return entity.ORDER_STATUS_NEW
	case sqlc.LomsOrderStatusAwaitingpayment:
		return entity.ORDER_STATUS_AWAITING_PAYMENT
	case sqlc.LomsOrderStatusFailed:
		return entity.ORDER_STATUS_AWAITING_FAILED
	case sqlc.LomsOrderStatusPaid:
		return entity.ORDER_STATUS_AWAITING_PAYED
	case sqlc.LomsOrderStatusCancelled:
		return entity.ORDER_STATUS_AWAITING_CANCELLED
	default:
		return entity.ORDER_STATUS_UNSPECIFIED
	}
}
