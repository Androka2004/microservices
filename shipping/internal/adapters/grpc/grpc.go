package grpc

import (
	"context"
	"fmt"

	"github.com/Androka2004/microservices-proto/golang/shipping"
	"github.com/Androka2004/microservices/shipping/internal/application/core/domain"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a Adapter) Create(ctx context.Context, request *shipping.CreateShippingRequest) (*shipping.CreateShippingResponse, error) {
	log.WithContext(ctx).Info("Generating shipping...")
	
	var items []domain.ShippingItem
	for _, item := range request.OrderItems {
		items = append(items, domain.ShippingItem{
			ProductCode: item.ProductCode,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}
	newShipping := domain.NewShipping(request.OrderId, items)
	result, err := a.api.CreateShipping(newShipping)
	if err != nil {
		return nil, status.New(codes.Internal, fmt.Sprintf("failed to create shipping record. %v", err)).Err()
	}
	return &shipping.CreateShippingResponse{
		OrderId:      result.OrderID,
		DeliveryDays: result.DeliveryDays,
	}, nil
}
