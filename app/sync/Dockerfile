FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o semantra-sync ./cmd/main.go

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/semantra-sync .

USER nobody
CMD ["./semantra-sync"]
