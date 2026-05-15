package product

import (
	"context"
	"fmt"
	"sync"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/product"
)

type InMemoryRepository struct {
	mu       sync.RWMutex
	lastInt  uint32
	products map[uint32]*entity.Product
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		mu:       sync.RWMutex{},
		lastInt:  0,
		products: make(map[uint32]*entity.Product),
	}
}

func (r *InMemoryRepository) Get(_ context.Context, sku uint32) (*entity.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	product, ok := r.products[sku]
	fmt.Println(ok)
	if !ok {
		return nil, errors.ErrProductNotFound
	}
	return product, nil
}

func (r *InMemoryRepository) Insert(_ context.Context, name string, price uint32) (*entity.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastInt++
	product := &entity.Product{
		Sku:   r.lastInt,
		Name:  name,
		Price: price,
	}
	r.products[product.Sku] = product
	return product, nil
}
