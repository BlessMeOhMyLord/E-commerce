package grpc

import (
	"context"
	"fmt"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type lomsClinet struct {
	clientLoms   lomspb.LomsClient
	clientStocks stockspb.StocksClient
}

func NewLOMSClient(clientLoms lomspb.LomsClient, clientStocks stockspb.StocksClient) *lomsClinet {
	return &lomsClinet{
		clientLoms:   clientLoms,
		clientStocks: clientStocks,
	}
}

func (c *lomsClinet) CreateOrder(ctx context.Context, userId int64, items []*port.Item) (int64, error) {
	response, err := c.clientLoms.CreateOrder(ctx, &lomspb.CreateOrderRequest{
		UserId: userId,
		Items:  converter.FromPortToProtoItems(items),
	})

	if err != nil {
		switch {
		case status.Code(err) == codes.FailedPrecondition:
			return 0, fmt.Errorf("CreateOrder: %w", port.ErrNotEnoughStock)
		default:
			return 0, fmt.Errorf("something get wrong in CreateOrder: %w", err)
		}
	}

	return response.GetOrderId(), nil
}

func (c *lomsClinet) GetStocks(ctx context.Context, sku uint32) (uint32, error) {
	responce, err := c.clientStocks.GetStock(ctx, &stockspb.GetStockRequest{
		Sku: sku,
	})
	if err != nil {
		switch {
		case status.Code(err) == codes.FailedPrecondition:
			return 0, fmt.Errorf("GetStocks: %w", port.ErrNotEnoughStock)
		default:
			return 0, fmt.Errorf("something get wrong in GetStocks: %w", err)
		}
	}

	return uint32(responce.GetCount()), nil
}
