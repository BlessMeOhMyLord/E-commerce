package port

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
)

type ProductInfo struct {
	Sku   uint32
	Name  string
	Price uint32
}
