package cart

import (
	"context"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
)

type InMemoryCartRepository struct {
	mu     sync.RWMutex
	orders map[int64]*entity.Cart
}

func NewInMemoryCartRepository() *InMemoryCartRepository {
	return &InMemoryCartRepository{
		orders: make(map[int64]*entity.Cart),
	}
}

func (r *InMemoryCartRepository) GetCart(_ context.Context, userId int64) (*entity.Cart, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	cart, ok := r.orders[userId]
	if !ok {
		cart = &entity.Cart{
			UserID: userId,
			Items:  make([]*entity.Item, 0),
		}
		r.orders[userId] = cart
		return cart, nil
	}
	return cart, nil
}

func (r *InMemoryCartRepository) AddItem(_ context.Context, userId int64, sku uint32, count uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cart, ok := r.orders[userId]
	if !ok {
		cart = &entity.Cart{
			UserID: userId,
			Items:  make([]*entity.Item, 0),
		}
		r.orders[userId] = cart
	}

	for i := range cart.Items {
		if cart.Items[i].SKU == sku {
			cart.Items[i].Count += count
			return nil
		}
	}

	cart.Items = append(cart.Items, &entity.Item{
		SKU:   sku,
		Count: count,
	})

	return nil
}

func (r *InMemoryCartRepository) DeleteItem(_ context.Context, userId int64, sku uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cart, ok := r.orders[userId]
	if !ok {
		return entity.ErrNoProductInCart
	}

	for i, item := range cart.Items {
		if item.SKU == sku {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			return nil
		}
	}

	return entity.ErrNoProductInCart
}

func (r *InMemoryCartRepository) ClearCart(_ context.Context, userId int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orders[userId] = &entity.Cart{
		UserID: userId,
		Items:  make([]*entity.Item, 0),
	}

	return nil
}
