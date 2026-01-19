FROM golang:1.23-alpine AS builder

WORKDIR /app

# Установка зависимостей для миграций
RUN apk add --no-cache git

# Копирование go mod файлов
COPY go.mod go.sum ./
RUN go mod download

# Установка goose
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

# Финальный образ
FROM alpine:latest

WORKDIR /app

# Установка зависимостей
RUN apk add --no-cache postgresql-client curl bash

# Копирование goose из builder
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Копирование файлов
COPY --from=builder /app/api /app/api
COPY --from=builder /app/migrations /app/migrations
COPY --from=builder /app/scripts /app/scripts

# Делаем скрипт исполняемым
RUN chmod +x /app/scripts/migrate.sh

EXPOSE 8080

CMD ["/app/api"]
