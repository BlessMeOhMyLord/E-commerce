package loms

import (
	"context"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errLoms "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/loms"
	errStocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
)

type (
	OrderRepository interface {
		Create(ctx context.Context, userId int64, items []entity.OrderItem, time time.Time) (int64, error)
		GetOrders(ctx context.Context, userId int64) ([]*entity.Order, error)
		GetOrder(ctx context.Context, orderId int64) (*entity.Order, error)
		UpdateStatus(ctx context.Context, orderId int64, newStatus entity.OrderStatus) error
	}
	StocksRepository interface {
		Get(ctx context.Context, sku uint32) (uint32, error)
		Update(ctx context.Context, sku uint32, count uint32) error
	}
	Transactor interface {
		WithTx(ctx context.Context, f func(ctx context.Context) error) error
	}
)

func NewLomsService(
	orderRepository OrderRepository,
	stocksRepository StocksRepository,
	transactor Transactor,
) *lomsService {
	return &lomsService{
		orderRepository:  orderRepository,
		stocksRepository: stocksRepository,
		tx:               transactor,
	}
}

type lomsService struct {
	orderRepository  OrderRepository
	stocksRepository StocksRepository
	tx               Transactor
}

func (s *lomsService) Create(ctx context.Context, userId int64, items []entity.OrderItem) (int64, error) {
	var orderId int64
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range items {
			count, err := s.stocksRepository.Get(ctx, item.Sku)
			if err != nil {
				return err
			}
			if count < item.Count {
				return errStocks.ErrNotEnoughStock
			}
			if err := s.stocksRepository.Update(ctx, item.Sku, count-item.Count); err != nil {
				return err
			}
		}

		id, err := s.orderRepository.Create(ctx, userId, items, time.Now())
		if err != nil {
			return err
		}

		orderId = id
		return nil
	})
	if err != nil {
		return 0, err
	}
	return orderId, nil
}

func (s *lomsService) GetOrders(ctx context.Context, userId int64) ([]*entity.Order, error) {
	return s.orderRepository.GetOrders(ctx, userId)
}

func (s *lomsService) GetOrder(ctx context.Context, orderID int64) (*entity.Order, error) {
	return s.orderRepository.GetOrder(ctx, orderID)
}

func (s *lomsService) UpdateStatus(ctx context.Context, orderID int64, newStatus entity.OrderStatus) error {
	order, err := s.orderRepository.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if !canTransition(order.Status, newStatus) {
		return errLoms.ErrInvalidStatusTransition
	}

	order.Status = newStatus
	return s.orderRepository.UpdateStatus(ctx, orderID, order.Status)
}

func canTransition(from, to entity.OrderStatus) bool {
	allowed := map[entity.OrderStatus][]entity.OrderStatus{
		entity.ORDER_STATUS_AWAITING_PAYMENT: {
			entity.ORDER_STATUS_AWAITING_PAYED,
			entity.ORDER_STATUS_AWAITING_CANCELLED,
		},
	}

	for _, status := range allowed[from] {
		if status == to {
			return true
		}
	}
	return false
}
