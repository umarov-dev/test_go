#!/bin/sh
set -e

echo "Ожидание запуска PostgreSQL..."

MIGRATIONS_DIR=${MIGRATIONS_DIR:-/app/migrations}

echo "Запуск миграций из $MIGRATIONS_DIR..."
goose -dir "$MIGRATIONS_DIR" postgres "host=$DB_HOST user=$DB_USER password=$DB_PASSWORD dbname=$DB_NAME port=$DB_PORT sslmode=disable" up

echo "Проверка статуса миграций..."
goose -dir "$MIGRATIONS_DIR" postgres "host=$DB_HOST user=$DB_USER password=$DB_PASSWORD dbname=$DB_NAME port=$DB_PORT sslmode=disable" status

echo "Миграции завершены успешно!"
