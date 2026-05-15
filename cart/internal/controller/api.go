package controller

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart"
	"go.uber.org/zap"
)

type API struct {
	CartServer *cart.CartServer
}

func New(logger *zap.Logger, itemService cart.ItemService, cartService cart.CartService) *API {
	return &API{
		CartServer: cart.NewCartServer(logger, itemService, cartService),
	}

}
