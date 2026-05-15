package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
)

// TODO: mocks

type (
	ItemService interface {
		AddItem(ctx context.Context, userId int64, sku uint32, count uint32) error
		DeleteItem(ctx context.Context, userId int64, sku uint32) error
	}

	CartService interface {
		ListCart(ctx context.Context, userId int64) (*entity.Cart, error)
		ClearCart(ctx context.Context, userId int64) error
		CreateOrder(ctx context.Context, userId int64) (int64, error)
	}
)

type CartServer struct {
	cart.UnimplementedCartServer
	logger      *zap.Logger
	itemService ItemService
	cartService CartService
}

func NewCartServer(
	logger *zap.Logger,
	itemService ItemService,
	cartService CartService,
) *CartServer {
	return &CartServer{
		logger:      logger,
		itemService: itemService,
		cartService: cartService,
	}
}
