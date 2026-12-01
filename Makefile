.PHONY: build up down logs fmt migrate-up migrate-down migrate-status

COMPOSE_FILE := deploy/docker-compose.yaml
BUILD_ENV_FILE ?= config/.env.example
ENV_FILE ?= config/.env

build:
	@docker compose --env-file "$(BUILD_ENV_FILE)" -f "$(COMPOSE_FILE)" build --quiet

up:
	./scripts/run.sh

down:
	docker compose --env-file "$(BUILD_ENV_FILE)" -f "$(COMPOSE_FILE)" down

logs:
	docker compose --env-file "$(ENV_FILE)" -f "$(COMPOSE_FILE)" logs --follow

fmt:
	cd backend && go fmt ./...

migrate-up:
	goose -dir migrations postgres "$(DATABASE_DSN)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_DSN)" down

migrate-status:
	goose -dir migrations postgres "$(DATABASE_DSN)" status