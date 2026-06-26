package ports

import "github.com/Androka2004/microservices/shipping/internal/application/core/domain"

type DBPort interface {
	Save(*domain.Shipping) error
}
