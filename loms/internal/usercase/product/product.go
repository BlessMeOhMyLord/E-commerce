package product

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

type (
	productRepository interface {
		Get(ctx context.Context, sku uint32) (*entity.Product, error)
		Insert(ctx context.Context, name string, price uint32) (*entity.Product, error)
	}
)

type productService struct {
	productRepository productRepository
}

func NewProductService(productRepository productRepository) *productService {
	return &productService{
		productRepository: productRepository,
	}
}

func (s *productService) CreateProduct(ctx context.Context, name string, price uint32) (*entity.Product, error) {
	return s.productRepository.Insert(ctx, name, price)
}

func (s *productService) GetProduct(ctx context.Context, sku uint32) (*entity.Product, error) {
	return s.productRepository.Get(ctx, sku)
}
