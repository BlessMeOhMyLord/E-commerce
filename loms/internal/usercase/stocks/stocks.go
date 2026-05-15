package stocks

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

type (
	stocksRepository interface {
		Get(ctx context.Context, sku uint32) (uint32, error)
		Update(ctx context.Context, sku uint32, count uint32) error
	}
	productRepository interface {
		Get(ctx context.Context, sku uint32) (*entity.Product, error)
	}
)

type StocksService struct {
	stocksRepository  stocksRepository
	productRepository productRepository
}

func NewStocksService(stocksRepository stocksRepository, productRepository productRepository) *StocksService {
	return &StocksService{
		stocksRepository:  stocksRepository,
		productRepository: productRepository,
	}
}

func (s *StocksService) GetStock(ctx context.Context, product entity.Product) (uint32, error) {
	return s.stocksRepository.Get(ctx, product.Sku)
}
func (s *StocksService) SetStock(ctx context.Context, item *entity.OrderItem) error {
	_, err := s.productRepository.Get(ctx, item.Sku)
	if err != nil {
		return err
	}
	err = s.stocksRepository.Update(ctx, item.Sku, item.Count)
	if err != nil {
		return err
	}
	return nil
}
