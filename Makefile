APP_ENV ?= local
GO ?= go
MAIN ?= .
COMPOSE ?= docker compose
INFRA_COMPOSE = $(COMPOSE) -f docker-compose.infra.yml
MIGRATE ?= migrate
MIGRATIONS_DIR ?= ./migrations
POSTGRES_DSN ?= postgres://postgres:postgres@localhost:5432/buy_ticket?sslmode=disable

.PHONY: help run run-local run-dev run-prod test lan up down restart ps logs infra-up infra-down infra-ps migrate-up migrate-down migrate-drop migrate-force

help:
	@echo "Targets:"
	@echo "  make run APP_ENV=local   # run app with selected APP_ENV"
	@echo "  make run-local           # run app with APP_ENV=local"
	@echo "  make run-dev             # run app with APP_ENV=dev"
	@echo "  make run-prod            # run app with APP_ENV=prod"
	@echo "  make test                # run go test ./..."
	@echo "  make infra-up            # 啟動 PostgreSQL、Redis 並等待就緒"
	@echo "  make infra-down          # 停止基礎設施並保留資料卷"
	@echo "  make infra-ps            # 查看基礎設施狀態"
	@echo "  make up                  # 建置並啟動兩個 API 與背景排程"
	@echo "  make down                # 停止兩個 API 與背景排程"
	@echo "  make restart             # restart docker compose services"
	@echo "  make ps                  # show docker compose services"
	@echo "  make logs                # tail docker compose logs"
	@echo "  make migrate-up          # run all up migrations on local postgres"
	@echo "  make migrate-down        # rollback one migration on local postgres"
	@echo "  make migrate-drop        # drop all database objects on local postgres"
	@echo "  make migrate-force VERSION=1  # force migration version"

run:
	APP_ENV=$(APP_ENV) $(GO) run $(MAIN)

run-local:
	APP_ENV=local $(GO) run $(MAIN)

run-dev:
	APP_ENV=dev $(GO) run $(MAIN)

run-prod:
	APP_ENV=prod $(GO) run $(MAIN)

test:
	$(GO) test ./...

lan:
	@docker network inspect buy-ticket-lan --format "{{.Name}}" || docker network create --driver bridge --subnet 10.20.0.0/24 --ip-range 10.20.0.128/25 buy-ticket-lan

infra-up: lan
	$(INFRA_COMPOSE) up -d --wait

infra-down:
	$(INFRA_COMPOSE) down

infra-ps:
	$(INFRA_COMPOSE) ps

up: lan
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart: lan
	$(COMPOSE) down
	$(COMPOSE) up -d --build

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(POSTGRES_DSN)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(POSTGRES_DSN)" down 1

migrate-drop:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(POSTGRES_DSN)" drop -f

migrate-force:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(POSTGRES_DSN)" force $(VERSION)
