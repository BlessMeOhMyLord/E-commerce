package entity

import "errors"

var (
	ErrNoProductInCart   = errors.New("no product in cart")
	ErrEmptyCart         = errors.New("empty cart")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrNotEnoughStock    = errors.New("not enough stock")
)

type Item struct {
	SKU   uint32
	Count uint32
	Name  string
	Price uint32
}
type Cart struct {
	UserID int64
	Items  []*Item
}
