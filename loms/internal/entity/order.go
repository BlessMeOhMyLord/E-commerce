package entity

import (
	"time"
)

type OrderStatus int

const (
	ORDER_STATUS_UNSPECIFIED OrderStatus = iota
	ORDER_STATUS_NEW
	ORDER_STATUS_AWAITING_PAYMENT
	ORDER_STATUS_AWAITING_FAILED
	ORDER_STATUS_AWAITING_PAYED
	ORDER_STATUS_AWAITING_CANCELLED
)

type OrderItem struct {
	Sku   uint32
	Count uint32
}
type Order struct {
	Id        int64
	UserId    int64
	Status    OrderStatus
	Items     []OrderItem
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (o *Order) SetStatus(newStatus OrderStatus) {
	o.Status = newStatus
	o.UpdatedAt = time.Now()
}
