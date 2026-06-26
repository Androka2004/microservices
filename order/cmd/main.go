package main

import (
	"log"

	"github.com/Androka2004/microservices/order/config"
	"github.com/Androka2004/microservices/order/internal/adapters/db"
	"github.com/Androka2004/microservices/order/internal/adapters/grpc"
	payment_adapter "github.com/Androka2004/microservices/order/internal/adapters/payment"
	shipping_adapter "github.com/Androka2004/microservices/order/internal/adapters/shipping"
	"github.com/Androka2004/microservices/order/internal/application/core/api"
)

func main() {
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("Failed to connect to database. Error: %v", err)
	}
	paymentAdapter, err := payment_adapter.NewAdapter(config.GetPaymentServiceUrl())
	if err != nil {
		log.Fatalf("Failed to connect to payment service. Error: %v", err)
	}
	shippingAdapter, err := shipping_adapter.NewAdapter(config.GetShippingServiceUrl())
	if err != nil {
		log.Fatalf("Failed to connect to shipping service. Error: %v", err)
	}
	application := api.NewApplication(dbAdapter, paymentAdapter, shippingAdapter)
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}
