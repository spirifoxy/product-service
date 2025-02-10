FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

# Get dependencies - will also be cached unless we change mod
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

FROM alpine:3.21

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/api .

CMD ["./api"]
