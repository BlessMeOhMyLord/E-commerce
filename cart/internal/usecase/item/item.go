package item

import (
	"context"
	"errors"
	"fmt"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
)

type (
	cartRepository interface {
		AddItem(ctx context.Context, userId int64, sku uint32, count uint32) error
		DeleteItem(ctx context.Context, userId int64, sku uint32) error
		ClearCart(ctx context.Context, userId int64) error
	}

	productClient interface {
		GetProduct(ctx context.Context, sku uint32) (*port.ProductInfo, error)
	}

	lomsClient interface {
		GetStocks(ctx context.Context, sku uint32) (uint32, error)
	}
)

type itemService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewItemService(repository cartRepository, product productClient, loms lomsClient) *itemService {
	return &itemService{
		cartRepository: repository,
		productClient:  product,
		lomsClient:     loms,
	}
}

func (s *itemService) AddItem(ctx context.Context, userId int64, sku uint32, count uint32) error {
	_, err := s.productClient.GetProduct(ctx, sku)

	if err != nil {
		switch {
		case errors.Is(err, port.ErrProductNotFound):
			return fmt.Errorf("get product info error: %w", entity.ErrProductNotFound)
		default:
			return err
		}
	}

	available, err := s.lomsClient.GetStocks(ctx, sku)
	if err != nil {
		switch {
		case errors.Is(err, port.ErrNotEnoughStock):
			return entity.ErrNotEnoughStock
		default:
			return err
		}
	}

	if count > available {
		return fmt.Errorf("insufficient stock, requested %d, got %d: %w",
			count,
			available,
			entity.ErrInsufficientStock,
		)
	}

	return s.cartRepository.AddItem(ctx, userId, sku, count)
}
func (s *itemService) DeleteItem(ctx context.Context, userId int64, sku uint32) error {
	if err := s.cartRepository.DeleteItem(ctx, userId, sku); err != nil {
		return err
	}
	return nil
}
