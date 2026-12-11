.PHONY: run env-up env-down env-cleanup env-port-forward env-port-close migrate-create migrate-up migrate-down help

include .env
export

export PROJECT_ROOT := $(shell pwd)

.DEFAULT_GOAL := help

POSTGRES_URL=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable

run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

deploy:
	@docker compose up -d --build todoapp

undeploy:
	@docker compose down todoapp

env-up:
	@docker compose up -d todoapp-postgres

env-down:
	@docker compose down todoapp-postgres port-forwarder

env-cleanup:
	@read -p "Очистить volume? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down todoapp-postgres port-forwarder && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata; \
	fi

env-port-forward:
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose down port-forwarder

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
		sudo rm -rf ${PROJECT_ROOT}/out/logs; \
		echo "Файлы логов очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi

docker-ps:
	@docker compose ps

help:
	@echo "Доступные цели:"
	@echo "  run              - Локальный запуск               "
	@echo "  deploy           - Запустить в docker контейнере  "
	@echo "  undeploy         - Остановить docker контейнер    "
	@echo "  env-up           - Запустить окружение            "
	@echo "  env-down         - Остановить окружение           "
	@echo "  env-cleanup      - Удалить данные окружения       "
	@echo "  env-port-forward - Открыть порт к базе            "
	@echo "  env-port-close   - Закрыть порт к базе            "
	@echo "  migrate-create   - Создать миграцию               "
	@echo "  migrate-up       - Применить миграции             "
	@echo "  migrate-down     - Откатить миграции              "
	@echo "  logs-cleanup     - Удалить все логи               "
	@echo "  help             - Все доступные цели             "