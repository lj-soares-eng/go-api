.PHONY: run test build docker-up docker-down tidy migrate

run:
	go run ./cmd/api

test:
	go test ./...

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

migrate:
	psql "postgres://$${DB_USERNAME:-postgres}:$${DB_PASSWORD:-postgres}@$${DB_HOST:-localhost}:$${DB_PORT:-5432}/$${DB_NAME:-goapi}?sslmode=disable" -f migrations/001_create_users.up.sql
