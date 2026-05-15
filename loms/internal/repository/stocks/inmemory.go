package stocks

import (
	"context"
	"sync"

	errors "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
)

type InMemoryRepository struct {
	mu     sync.RWMutex
	stocks map[uint32]uint32
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		mu:     sync.RWMutex{},
		stocks: make(map[uint32]uint32),
	}
}

func (r *InMemoryRepository) Get(_ context.Context, sku uint32) (uint32, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count, ok := r.stocks[sku]
	if !ok {
		return 0, errors.ErrNoProductStock
	}
	return count, nil
}

func (r *InMemoryRepository) Update(_ context.Context, sku uint32, reserve uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stocks[sku] = reserve
	return nil
}
