package loms

import (
	"context"
	"sync"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/loms"
)

type InMemoryRepository struct {
	mu     sync.RWMutex
	nextId int64
	orders map[int64][]*entity.Order
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		mu:     sync.RWMutex{},
		nextId: 0,
		orders: make(map[int64][]*entity.Order),
	}
}

func (r *InMemoryRepository) Create(_ context.Context, userId int64, items []entity.OrderItem, time time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextId++
	order := &entity.Order{
		Id:        r.nextId,
		UserId:    userId,
		Status:    entity.ORDER_STATUS_AWAITING_PAYMENT,
		Items:     items,
		CreatedAt: time,
		UpdatedAt: time,
	}
	r.orders[order.UserId] = append(r.orders[order.UserId], order)
	return order.Id, nil
}

func (r *InMemoryRepository) GetOrders(_ context.Context, userId int64) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.orders[userId], nil
}

func (r *InMemoryRepository) GetOrder(_ context.Context, orderId int64) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, orders := range r.orders {
		for _, order := range orders {
			if order.Id == orderId {
				return order, nil
			}
		}
	}

	return nil, errors.ErrOrderNotFound
}

func (r *InMemoryRepository) UpdateStatus(_ context.Context, orderId int64, newStatus entity.OrderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for userID, orders := range r.orders {
		for i, order := range orders {
			if order.Id == orderId {
				r.orders[userID][i].SetStatus(newStatus)
				return nil
			}
		}
	}

	return errors.ErrOrderNotFound
}
