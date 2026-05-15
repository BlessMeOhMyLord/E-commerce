package stocks

import "errors"

var (
	ErrNoProductStock = errors.New("no product stock")
	ErrNotEnoughStock = errors.New("not enough stock")
)
