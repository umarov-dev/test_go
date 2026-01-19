## Содержание

- [Описание проекта](#описание-проекта)
- [Архитектура проекта](#архитектура-проекта)
- [Модели данных](#модели-данных)
- [API Endpoints](#api-endpoints)
- [Валидация](#валидация)
- [Технологии](#технологии)
- [Запуск проекта](#запуск-проекта)
- [Управление приложением](#управление-приложением)
- [Тестирование](#тестирование)
- [Примеры использования](#примеры-использования)
- [Health Check](#health-check)

## Описание проекта

Проект предоставляет API для создания и управления чатами и сообщениями. Реализованы следующие возможности:

- Создание чатов с валидацией заголовка
- Отправка сообщений в чаты
- Получение чата с последними N сообщениями
- Удаление чата вместе со всеми сообщениями (каскадное удаление)

## Архитектура проекта

Проект структурирован следующим образом:

```
|-- cmd/
|   |-- api/
|       |-- main.go              # Точка входа приложения
|-- internal/
|   |-- models/                  # GORM модели
|   |   |-- chat.go
|   |   |-- message.go
|   |-- handlers/                # HTTP обработчики
|   |   |-- chat_handler.go
|   |   |-- chat_handler_test.go
|   |-- services/                # Бизнес-логика
|   |   |-- chat_service.go
|   |   |-- message_service.go
|   |-- database/                # Работа с БД
|       |-- database.go
|-- migrations/                  # Миграции goose
|   |-- 20240101000001_create_chats.sql
|   |-- 20240101000002_create_messages.sql
|-- tests/                      # Тесты
|   |-- chat_handler_test.go
|-- scripts/                    # Вспомогательные скрипты
|   |-- migrate.sh
|   |-- show_port.sh
|-- Makefile                    # Команды для автоматизации
|-- docker-compose.yml           # Конфигурация Docker Compose
|-- Dockerfile                   # Образ приложения
|-- go.mod                       # Зависимости Go
|-- README.md                    # Документация
```

### Разделение ответственности:

- **models/** - Определение структуры данных (GORM модели)
- **handlers/** - HTTP обработчики, работа с запросами/ответами
- **services/** - Бизнес-логика, валидация
- **database/** - Инициализация подключения к БД
- **migrations/** - SQL миграции для создания схемы БД

## Модели данных

### Chat (Чат)
- `id`: int (первичный ключ)
- `title`: string (не пустой, длина 1-200 символов)
- `created_at`: datetime
- `updated_at`: datetime

### Message (Сообщение)
- `id`: int (первичный ключ)
- `chat_id`: int (внешний ключ на Chat)
- `text`: string (не пустой, длина 1-1000 символов)
- `created_at`: datetime
- `updated_at`: datetime

**Связь**: Chat 1—N Message (один ко многим)

## API Endpoints

### POST /chats/
Создает новый чат

**Request Body:**
```json
{
  "title": "Название чата"
}
```

**Response:** 201 Created
```json
{
  "id": 1,
  "title": "Название чата",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

### POST /chats/{id}/messages/
Отправляет сообщение в чат

**Request Body:**
```json
{
  "text": "Текст сообщения"
}
```

**Response:** 201 Created
```json
{
  "id": 1,
  "chat_id": 1,
  "text": "Текст сообщения",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

**Ошибки:**
- 404 Not Found - если чат не существует

### GET /chats/{id}
Получает чат и последние N сообщений

**Query Parameters:**
- `limit` (опционально) - количество сообщений (по умолчанию 20, максимум 100)

**Response:** 200 OK
```json
{
  "id": 1,
  "title": "Название чата",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z",
  "messages": [
    {
      "id": 1,
      "chat_id": 1,
      "text": "Сообщение 1",
      "created_at": "2024-01-01T12:00:00Z",
      "updated_at": "2024-01-01T12:00:00Z"
    }
  ]
}
```

**Ошибки:**
- 404 Not Found - если чат не существует

### DELETE /chats/{id}
Удаляет чат вместе со всеми сообщениями

**Response:** 204 No Content

**Ошибки:**
- 404 Not Found - если чат не существует

## Валидация

### Title (заголовок чата)
- Не может быть пустым
- Длина от 1 до 200 символов

### Text (текст сообщения)
- Не может быть пустым
- Длина от 1 до 1000 символов

## Технологии

- **Go 1.23** - язык программирования
- **net/http** - HTTP сервер
- **GORM** - ORM для работы с БД
- **PostgreSQL** - база данных
- **goose** - миграции БД
- **gorilla/mux** - роутер
- **Docker & Docker Compose** - контейнеризация

## Запуск проекта

### Требования

- Docker и Docker Compose установлены
- Go 1.23+ (для локальной разработки и тестов)

### Первоначальная сборка и запуск

#### Способ 1: Через Makefile (рекомендуется)

1. Выполните первоначальную сборку и запуск:
```bash
make up-build
```

Эта команда:
- Соберет Docker образы (`--build`)
- Запустит все сервисы в фоновом режиме (`-d`)
- Применит миграции базы данных
- Запустит API сервер

3. Проверьте статус:
```bash
make status
```


#### Способ 2: Через Docker Compose напрямую

1. Выполните сборку и запуск:
```bash
docker compose up --build -d
```

### Работа с проектом после первоначальной сборки

После первой сборки образы уже созданы, поэтому можно использовать более быстрые команды:

#### Через Makefile:

```bash
# Запуск (без пересборки)
make up

# Остановка
make down

# Перезапуск
make restart

# Просмотр логов API
make logs

# Просмотр всех логов
make logs-all

# Статус контейнеров
make status
```

#### Через Docker Compose:

```bash
# Запуск (без пересборки)
docker compose up -d

# Остановка
docker compose down

# Перезапуск
docker compose restart

# Просмотр логов
docker compose logs -f api
```
**Обычная работа (без изменений кода):**
```bash
make up      # Просто запускает существующие контейнеры
make down    # Останавливает
```

**После изменений кода:**
```bash
make up-build    # Пересобирает и запускает
# или
docker compose up --build -d
```

### Проверка работы API

После запуска:

1. Проверьте health endpoint:
```bash
curl http://localhost:$(docker compose port api 8080 | cut -d: -f2)/health
```

Должен вернуться ответ: `OK`

### Остановка приложения

**Остановка с сохранением данных:**
```bash
make down
# или
docker compose down
```
Это остановит контейнеры, но сохранит данные в базе данных. При следующем запуске данные будут доступны.

**Остановка с удалением всех данных:**
```bash
make down-clean
# или
docker compose down -v
```

**Примечание:** PostgreSQL работает только внутри Docker сети и не пробрасывается на хост. Это безопаснее и проще в использовании.

### Локальная разработка

1. Убедитесь, что PostgreSQL запущен и доступен на `localhost:5432`

2. Создайте базу данных:
```bash
createdb chats_db
```

3. Установите зависимости:
```bash
go mod download
```

4. Запустите миграции (если используете goose):
```bash
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=chats_db sslmode=disable" up
```

5. Запустите приложение:
```bash
go run cmd/api/main.go
```

## Управление приложением

### Остановка приложения

**Остановка с сохранением данных (рекомендуется):**
```bash
docker compose down
```
Это остановит контейнеры, но сохранит данные в базе данных. При следующем запуске данные будут доступны.

**Остановка с удалением всех данных:**
```bash
docker compose down -v
```
**Внимание:** Это удалит все данные из базы данных (valuies)!

**Остановка при запуске в foreground режиме:**
Если проект запущен в терминале и вы видите логи:
1. Нажмите `Ctrl+C` для остановки
2. Затем выполните:
```bash
docker compose down
```

### Просмотр статуса контейнеров

```bash
# Статус всех сервисов
docker compose ps

# Детальная информация
docker compose ps -a
```

### Просмотр логов

```bash
# Все сервисы
docker compose logs

# Только API сервис
docker compose logs api

# Только база данных
docker compose logs postgres

# Только миграции
docker compose logs migrations

# Следить за логами в реальном времени
docker compose logs -f api

# Последние 100 строк логов
docker compose logs --tail=100 api
```

### Перезапуск приложения

```bash
# Перезапуск всех сервисов
docker compose restart

# Перезапуск только API
docker compose restart api

# Полная перезагрузка (остановка и запуск)
docker compose down
docker compose up -d
```

### Очистка

```bash
# Удалить остановленные контейнеры
docker compose rm

# Удалить контейнеры и volumes (все данные)
docker compose down -v --remove-orphans

```

## Тестирование

### Запуск тестов

#### Способ 1: Автоматическая подготовка (рекомендуется)
```bash
make test-full
```
Эта команда автоматически:
- Запустит PostgreSQL контейнер
- Дождется его готовности
- Запустит тесты

#### Способ 2: Ручная подготовка
```bash
# 1. Запустите PostgreSQL
make up
# или
docker compose up -d postgres

# 2. Запустите тесты
make test
```

#### Способ 3: Напрямую через Go
```bash
go test ./tests/... -v
```

### Требования для тестов

Тесты используют **ту же базу данных PostgreSQL `chats_db`**, что и приложение:

**Параметры подключения:**
- Host: `localhost`
- Port: `5432`
- User: `postgres`
- Password: `postgres`
- Database: `chats_db` (та же БД, что используется приложением)

**Важно:** 
- PostgreSQL должен быть запущен (через Docker или локально)
- Порт 5432 пробрасывается из Docker контейнера на хост для тестов
- Тесты автоматически очищают тестовые данные перед и после каждого теста
- Тесты проверяют доступность БД перед запуском и завершаются с ошибкой, если БД недоступна
- Тесты используют фильтрацию по названию чата (`Test Chat%`) для изоляции тестовых данных


### Устранение проблем

**Ошибка: "connection refused" или "failed to connect"**
```bash
# Убедитесь, что PostgreSQL запущен
docker compose ps

# Если не запущен, запустите
docker compose up -d postgres

# Проверьте, что порт пробрасывается
docker compose port postgres 5432
# Должно показать: 0.0.0.0:5432
```


## Примеры использования

### Создание чата
```bash
curl -X POST http://localhost:8080/chats/ \
  -H "Content-Type: application/json" \
  -d '{"title": "Мой первый чат"}'
```

### Отправка сообщения
```bash
curl -X POST http://localhost:8080/chats/1/messages/ \
  -H "Content-Type: application/json" \
  -d '{"text": "Привет, это мое первое сообщение!"}'
```

### Получение чата с сообщениями
```bash
curl http://localhost:8080/chats/1?limit=10
```

### Удаление чата
```bash
curl -X DELETE http://localhost:8080/chats/1
```

**Примечание:** Замените `PORT` на реальный порт, который можно узнать командой:
```bash
docker compose port api 8080
```

Или используйте переменную:
```bash
PORT=$(docker compose port api 8080 | cut -d: -f2)
curl -X POST http://localhost:$PORT/chats/ \
  -H "Content-Type: application/json" \
  -d '{"title": "Мой первый чат"}'
```

## Health Check

Для проверки работоспособности API доступен endpoint:

```bash
curl http://localhost:8080/health
```