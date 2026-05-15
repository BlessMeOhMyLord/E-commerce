package controller

import (
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/stocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/product"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/loms"
	"go.uber.org/zap"
)

type API struct {
	StockServer   *stocks.StocksServer
	ProductServer *product.ProductServer
	LomsServer    *loms.LomsServer
}

func NewAPI(logger *zap.Logger, StockService stocks.StocksService,
	ProductService product.ProductService, LomsService loms.LomsService) *API {
	return &API{
		StockServer:   stocks.NewStocksServer(logger, StockService),
		ProductServer: product.NewProductServer(logger, ProductService),
		LomsServer:    loms.NewLomsServer(logger, LomsService),
	}
}
