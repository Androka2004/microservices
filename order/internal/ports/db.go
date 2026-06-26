package ports

import "github.com/Androka2004/microservices/order/internal/application/core/domain"

type DBPort interface {
	Get(id string) (domain.Order, error)
	Save(*domain.Order) error
	Update(*domain.Order) error
	GetProduct(productCode string) (domain.Product, error)
}
