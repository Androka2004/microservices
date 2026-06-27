FROM golang:alpine AS builder

WORKDIR /workspace

COPY microservices-proto/golang/payment/ microservices-proto/golang/payment/

COPY microservices/payment/ microservices/payment/

WORKDIR /workspace/microservices/payment
RUN CGO_ENABLED=0 GOOS=linux go build -o /payment-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /payment-service .
EXPOSE 3001
CMD ["./payment-service"]