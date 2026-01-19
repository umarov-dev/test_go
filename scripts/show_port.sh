#!/bin/sh
# Скрипт для показа порта API после запуска

echo ""
echo "------------------------------------------------"
echo "Поиск порта API..."
echo "------------------------------------------------"

# Получаем порт из docker compose
PORT=$(docker compose port api 8080 2>/dev/null | cut -d: -f2)

if [ -z "$PORT" ]; then
    echo "Не удалось определить порт. Контейнер может не запущен."
    echo "Выполните: docker compose ps"
else
    echo ""
    echo "API работает на: http://localhost:$PORT"
    echo "Проверка работоспособности: http://localhost:$PORT/health"
    echo ""
    echo "------------------------------------------------"
fi
