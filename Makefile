include .env

.PHONY: run build test migrate-up migrate-down goose-create docker-up docker-down

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose -dir ./migrations postgres "host=$$DB_HOST port=$$DB_PORT user=$$DB_USER password=$$DB_PASSWORD dbname=$$DB_NAME sslmode=$$DB_SSLMODE" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose -dir ./migrations postgres "host=$$DB_HOST port=$$DB_PORT user=$$DB_USER password=$$DB_PASSWORD dbname=$$DB_NAME sslmode=$$DB_SSLMODE" down

goose-create:
	@if [ -z "$(name)" ]; then echo "Usage: make goose-create name=add_table"; exit 1; fi
	go run github.com/pressly/goose/v3/cmd/goose -dir ./migrations create $(name) sql

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v


