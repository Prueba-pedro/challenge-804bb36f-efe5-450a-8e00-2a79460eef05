FROM golang:1.20 AS builder
WORKDIR /app
COPY go.mod go.sum./
RUN go mod download
COPY..
RUN go build -o transaction-service

FROM alpine:latest
COPY --from=builder /app/transaction-service /usr/local/bin/transaction-service
EXPOSE 50051
CMD ["transaction-service"]