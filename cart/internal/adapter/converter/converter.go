package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
)

func FromPortToProtoItems(items []*port.Item) []*lomspb.Item {
	protoItems := make([]*lomspb.Item, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		protoItems = append(protoItems, &lomspb.Item{
			Sku:   item.SKU,
			Count: item.Count,
		})
	}

	return protoItems
}
