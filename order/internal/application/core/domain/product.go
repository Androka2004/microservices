package domain

import "errors"

var ErrProductNotFound = errors.New("product not found in catalog")

type Product struct {
	ID          int64
	ProductCode string
	Name        string
}
