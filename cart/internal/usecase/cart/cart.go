package cart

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
		GetCart(ctx context.Context, userId int64) (*entity.Cart, error)
	}

	productClient interface {
		GetProduct(ctx context.Context, sku uint32) (*port.ProductInfo, error)
	}

	lomsClient interface {
		GetStocks(ctx context.Context, sku uint32) (uint32, error)
		CreateOrder(ctx context.Context, userId int64, items []*port.Item) (int64, error)
	}
)

type cartService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewCartService(repository cartRepository, product productClient, loms lomsClient) *cartService {
	return &cartService{
		cartRepository: repository,
		productClient:  product,
		lomsClient:     loms,
	}
}

func (s *cartService) ListCart(ctx context.Context, userId int64) (*entity.Cart, error) {
	cart, err := s.cartRepository.GetCart(ctx, userId)
	if err != nil {
		return nil, err
	}
	for i, item := range cart.Items {
		product, err := s.productClient.GetProduct(ctx, item.SKU)
		if err != nil {
			switch {
			case errors.Is(err, port.ErrProductNotFound):
				return nil, fmt.Errorf("get product info error: %w", entity.ErrProductNotFound)
			default:
				return nil, err
			}
		}
		cart.Items[i].Name = product.Name
		cart.Items[i].Price = product.Price
	}
	return cart, nil
}

func (s *cartService) ClearCart(ctx context.Context, userId int64) error {
	return s.cartRepository.ClearCart(ctx, userId)
}

func (s *cartService) CreateOrder(ctx context.Context, userId int64) (int64, error) {
	cart, err := s.cartRepository.GetCart(ctx, userId)
	if err != nil {
		return 0, err
	}

	if len(cart.Items) == 0 {
		return 0, entity.ErrEmptyCart
	}

	items := make([]*port.Item, 0, len(cart.Items))
	for _, item := range cart.Items {
		items = append(items, &port.Item{
			SKU:   item.SKU,
			Count: item.Count,
		})
	}
	orderId, err := s.lomsClient.CreateOrder(ctx, userId, items)
	if err != nil {
		switch {
		case errors.Is(err, port.ErrNotEnoughStock):
			return 0, entity.ErrNotEnoughStock
		default:
			return 0, err
		}
	}

	if err := s.cartRepository.ClearCart(ctx, userId); err != nil {
		return orderId, err
	}
	return orderId, nil
}
