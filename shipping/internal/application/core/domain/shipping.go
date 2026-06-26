package domain

import "time"

type ShippingItem struct {
	ProductCode string
	UnitPrice   float32
	Quantity    int32
}

type Shipping struct {
	ID           int64
	OrderID      int64
	Items        []ShippingItem
	DeliveryDays int32
	CreatedAt    int64
}

func NewShipping(orderID int64, items []ShippingItem) Shipping {
	var totalQty int32
	for _, item := range items {
		totalQty += item.Quantity
	}
	return Shipping{
		OrderID:      orderID,
		Items:        items,
		DeliveryDays: 1 + totalQty/5,
		CreatedAt:    time.Now().Unix(),
	}
}
