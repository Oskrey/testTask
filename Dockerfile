# Используем официальный образ Go как базовый
FROM golang:1.23-alpine AS builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем исходники приложения в рабочую директорию
COPY . .
# Скачиваем все зависимости
RUN go mod download

RUN go install github.com/swaggo/swag/cmd/swag@latest
# Собираем приложение
RUN swag init -g cmd/main.go 
RUN go build -o main ./cmd

RUN go install github.com/pressly/goose/v3/cmd/goose@v3.11.0
# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder /app/main /main
COPY --from=builder /app/docs /docs/
COPY --from=builder /go/bin/goose /usr/bin/goose
COPY ./config/.env  .
COPY ./migrations/ /migrations 

# Открываем порт 8080
EXPOSE 8080

# Запускаем приложение
CMD ["/main"]
