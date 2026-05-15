package grpc

import (
	"context"
	"fmt"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type productClient struct {
	clientProduct productpb.ProductServiceClient
}

func NewProductClient(c productpb.ProductServiceClient) *productClient {
	return &productClient{
		clientProduct: c,
	}
}

func (c *productClient) GetProduct(ctx context.Context, sku uint32) (*port.ProductInfo, error) {
	response, err := c.clientProduct.GetProduct(ctx, &productpb.GetProductRequest{
		Sku: sku,
	})
	if err != nil {
		switch {
		case status.Code(err) == codes.NotFound:
			return nil, fmt.Errorf("GetProduct: %w", port.ErrProductNotFound)
		}
		return nil, fmt.Errorf("Something get wrong in GetProduct: %w", port.ErrProductNotFound)
	}

	return &port.ProductInfo{
		Name:  response.GetName(),
		Price: response.GetPrice(),
	}, nil
}
