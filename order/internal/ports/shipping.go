package ports

import "github.com/Androka2004/microservices/order/internal/application/core/domain"

type ShippingPort interface {
	Ship(order *domain.Order) error
}
