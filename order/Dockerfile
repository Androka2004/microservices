FROM golang:alpine AS builder

WORKDIR /workspace

COPY microservices-proto/golang/order/   microservices-proto/golang/order/
COPY microservices-proto/golang/payment/ microservices-proto/golang/payment/
COPY microservices-proto/golang/shipping/ microservices-proto/golang/shipping/

COPY microservices/order/ microservices/order/

WORKDIR /workspace/microservices/order
RUN CGO_ENABLED=0 GOOS=linux go build -o /order-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /order-service .
EXPOSE 3000
CMD ["./order-service"]
