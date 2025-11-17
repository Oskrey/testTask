FROM golang:1.24.6-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git curl

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/swaggo/swag/cmd/swag@latest

RUN swag init -g cmd/main.go -o docs --parseDependency --parseInternal

RUN go build -o main ./cmd

RUN go install github.com/pressly/goose/v3/cmd/goose@v3.11.0


FROM alpine:latest

WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/main ./main

COPY --from=builder /app/docs ./docs

COPY --from=builder /go/bin/goose /usr/bin/goose

COPY ./.env .env

COPY ./internal/Repository/postgres/migrations /migrations

EXPOSE 8080

CMD ["./main"]
