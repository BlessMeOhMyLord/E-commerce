package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
)

func FromEntityToProtoItems(items []*entity.Item) *cartpb.ListCartResponse {
	newItems := make([]*cartpb.Item, 0, len(items))
	amount := uint32(0)

	for _, item := range items {
		newItems = append(newItems, &cartpb.Item{
			Sku:   item.SKU,
			Name:  item.Name,
			Price: item.Price,
			Count: item.Count,
		})
		amount += item.Count * item.Price
	}
	return &cartpb.ListCartResponse{
		Items:      newItems,
		TotalPrice: amount,
	}
}
