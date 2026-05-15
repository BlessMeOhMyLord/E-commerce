package entity

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
)

type Product struct {
	SKU   uint32
	Name  string
	Price uint32
}

func NewProduct(sku uint32, name string, price uint32) *Product {
	return &Product{
		SKU:   sku,
		Name:  name,
		Price: price,
	}
}
