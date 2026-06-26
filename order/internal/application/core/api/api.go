package api

import (
	"errors"

	"github.com/Androka2004/microservices/order/internal/application/core/domain"
	"github.com/Androka2004/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db       ports.DBPort
	payment  ports.PaymentPort
	shipping ports.ShippingPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort, shipping ports.ShippingPort) *Application {
	return &Application{
		db:       db,
		payment:  payment,
		shipping: shipping,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	if order.TotalQuantity() > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "Order cannot have more than 50 items in total (got %d).", order.TotalQuantity())
	}
	for _, item := range order.OrderItems {
		if _, err := a.db.GetProduct(item.ProductCode); errors.Is(err, domain.ErrProductNotFound) {
			return domain.Order{}, status.Errorf(codes.NotFound, "product %q not found in catalog", item.ProductCode)
		} else if err != nil {
			return domain.Order{}, status.Errorf(codes.Internal, "failed to validate product %q: %v", item.ProductCode, err)
		}
	}
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		order.Status = "Canceled"
		_ = a.db.Update(&order)
		return domain.Order{}, paymentErr
	}
	order.Status = "Paid"
	if err := a.db.Update(&order); err != nil {
		return domain.Order{}, err
	}
	if err := a.shipping.Ship(&order); err != nil {
		return domain.Order{}, err
	}
	return order, nil
}
