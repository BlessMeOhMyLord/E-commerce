package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	lomsv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
)

func CreateOrderItemsFromProto(items []*lomsv1.Item) []entity.OrderItem {
	orderItems := make([]entity.OrderItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		orderItems = append(orderItems, entity.OrderItem{
			Sku:   item.GetSku(),
			Count: item.GetCount(),
		})
	}

	return orderItems
}

func OrderItemsToProto(items []entity.OrderItem) []*lomsv1.Item {
	protoItems := make([]*lomsv1.Item, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, &lomsv1.Item{
			Sku:   item.Sku,
			Count: item.Count,
		})
	}

	return protoItems
}

func OrderStatusToProto(orderStatus entity.OrderStatus) lomsv1.OrderStatus {
	switch orderStatus {
	case entity.ORDER_STATUS_UNSPECIFIED:
		return lomsv1.OrderStatus_ORDER_STATUS_UNSPECIFIED
	case entity.ORDER_STATUS_NEW:
		return lomsv1.OrderStatus_ORDER_STATUS_NEW
	case entity.ORDER_STATUS_AWAITING_PAYMENT:
		return lomsv1.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT
	case entity.ORDER_STATUS_AWAITING_FAILED:
		return lomsv1.OrderStatus_ORDER_STATUS_FAILED
	case entity.ORDER_STATUS_AWAITING_PAYED:
		return lomsv1.OrderStatus_ORDER_STATUS_PAID
	case entity.ORDER_STATUS_AWAITING_CANCELLED:
		return lomsv1.OrderStatus_ORDER_STATUS_CANCELLED
	default:
		return lomsv1.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}
