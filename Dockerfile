# --- Build stage ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=1
RUN go build -o /app/forum ./cmd/server

# --- Runtime stage ---
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/forum ./forum
COPY --from=builder /app/web ./web
COPY --from=builder /app/internal/database/migrations.sql ./internal/database/migrations.sql

RUN mkdir -p /app/data

EXPOSE 8080

CMD ["./forum"]
