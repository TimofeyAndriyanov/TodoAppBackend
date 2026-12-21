.PHONY: run env-up env-down env-cleanup env-port-forward env-port-close migrate-create migrate-up migrate-down service-init service-deploy service-undeploy service-cleanup logs-cleanup docker-ps swagger-gen help

include .env
export

export PROJECT_ROOT := $(shell pwd)

.DEFAULT_GOAL := help

POSTGRES_URL=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable

service-init: env-up migrate-up swagger-gen todoapp-deploy

service-deploy: env-up todoapp-deploy

service-undeploy: env-down todoapp-undeploy

service-cleanup: env-cleanup todoapp-undeploy

run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	export REDIS_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

todoapp-deploy:
	@docker compose up -d --build todoapp

todoapp-undeploy:
	@docker compose down todoapp

env-up:
	@docker compose up -d --wait todoapp-postgres todoapp-redis

env-down:
	@docker compose down todoapp-postgres todoapp-redis postgres-forwarder redis-forwarder

env-cleanup:
	@read -p "Очистить PostgreSQL volume? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose stop todoapp-postgres port-forwarder && \
		docker compose run --rm --no-deps \
			--user 0:0 \
			--entrypoint sh \
			todoapp-postgres \
			-c 'rm -rf /var/lib/postgresql/* /var/lib/postgresql/.[!.]*'; \
	fi


env-port-forward: postgres-port-forward redis-port-forward

env-port-close: postgres-port-close redis-port-close

postgres-port-forward:
	@docker compose up -d postgres-forwarder

postgres-port-close:
	@docker compose down postgres-forwarder

redis-port-forward:
	@docker compose up -d redis-forwarder

redis-port-close:
	@docker compose down redis-forwarder

migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate-create name=name_new_version_database"; \
		exit 1; \
	fi

	@docker compose run --rm todoapp-postgres-migrate \
		create -ext sql -dir /migrations -seq "$(name)"

migrate-up:
	@docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database $(POSTGRES_URL) \
		up

migrate-down:
	@docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database $(POSTGRES_URL) \
		down

logs-cleanup:
	@read -p "Очистить все log файлы? Опасность утери логов. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs; \
		echo "Файлы логов очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi

docker-ps:
	@docker compose ps

swagger-gen:
	@docker compose run --rm swagger \
		init \
		-g cmd/todoapp/main.go \
		-o docs \
		--parseInternal \
		--parseDependency

help:
	@echo "Доступные цели:"
	@echo "  run              - Локальный запуск                           "
	@echo "  service-init     - Запустить в docker контейнере              "
	@echo "  service-deploy   - Запустить в docker контейнере              "
	@echo "  service-undeploy   - Запустить в docker контейнере              "
	@echo "  todoapp-deploy   - Запустить в docker контейнере              "
	@echo "  todoapp-undeploy - Остановить docker контейнер                "
	@echo "  env-up           - Запустить окружение                        "
	@echo "  env-down         - Остановить окружение                       "
	@echo "  env-cleanup      - Удалить данные окружения                   "
	@echo "  env-port-forward - Открыть порт к базе                        "
	@echo "  env-port-close   - Закрыть порт к базе                        "
	@echo "  migrate-create   - Создать миграцию                           "
	@echo "  migrate-up       - Применить миграции                         "
	@echo "  migrate-down     - Откатить миграции                          "
	@echo "  logs-cleanup     - Удалить все логи                           "
	@echo "  docker-ps        - Просмотр запущенных контейнеров в compose  "
	@echo "  swagger-gen      - Базовая генерация swagger'а                "
	@echo "  help             - Все доступные цели                         "
