package loms

import "errors"

var (
	ErrOrderNotFound           = errors.New("loms not found")
	ErrInvalidOrderID          = errors.New("invalid order id")
	ErrInvalidStatus           = errors.New("invalid order status")
	ErrInvalidStatusTransition = errors.New("invalid status translation")
)
