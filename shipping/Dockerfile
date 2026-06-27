FROM golang:alpine AS builder

WORKDIR /workspace

COPY microservices-proto/golang/shipping/ microservices-proto/golang/shipping/

COPY microservices/shipping/ microservices/shipping/

WORKDIR /workspace/microservices/shipping
RUN CGO_ENABLED=0 GOOS=linux go build -o /shipping-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /shipping-service .
EXPOSE 3002
CMD ["./shipping-service"]
