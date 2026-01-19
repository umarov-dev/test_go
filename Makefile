DOCKER_COMPOSE = docker compose
GO = go

# Сборка и запуск
build:
	$(DOCKER_COMPOSE) build

up:
	$(DOCKER_COMPOSE) up -d

# Запуск с пересборкой
up-build:
	$(DOCKER_COMPOSE) up --build -d

down:
	$(DOCKER_COMPOSE) down

# Логи
logs:
	$(DOCKER_COMPOSE) logs -f api

logs-all:
	$(DOCKER_COMPOSE) logs -f

# Статус
status:
	$(DOCKER_COMPOSE) ps

# Тесты (требует запущенный PostgreSQL и тестовую БД chats_test)
test:
	@echo "Убедитесь, что PostgreSQL запущен и БД chats_test создана"
	@echo "Используйте: make test-setup для автоматической подготовки"
	$(GO) test ./tests/... -v

# Подготовка к тестам (запуск PostgreSQL и создание тестовой БД)
test-setup:
	@echo "Запускаем PostgreSQL..."
	$(DOCKER_COMPOSE) up -d postgres
	@echo "Проверяем готовность PostgreSQL..."
	@until docker compose exec -T postgres pg_isready -U postgres >/dev/null 2>&1; do \
		echo "Ожидание готовности PostgreSQL..."; \
	done
	@echo "PostgreSQL готов!"
	@echo "Создаем тестовую БД chats_test..."
	@docker compose exec -T postgres psql -U postgres -c "SELECT 1 FROM pg_database WHERE datname='chats_test'" | grep -q 1 || \
		docker compose exec -T postgres psql -U postgres -c "CREATE DATABASE chats_test;" && \
		echo "БД chats_test создана" || echo "БД chats_test уже существует"
	@echo "Готово! Теперь можно запускать: make test"

# Запуск тестов с автоматической подготовкой
test-full: test-setup test

# Миграции (локально, требует установленный goose)
migrate-up:
	goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=chats_db sslmode=disable" up

migrate-down:
	goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=chats_db sslmode=disable" down

# Очистка
clean:
	$(DOCKER_COMPOSE) down -v
	$(GO) clean

# Остановка с удалением данных
down-clean:
	$(DOCKER_COMPOSE) down -v

# Перезапуск
restart: down up

# Перезапуск только API
restart-api:
	$(DOCKER_COMPOSE) restart api
