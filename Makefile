.PHONY: tidy run build sqlc migrate-up migrate-down compose-up compose-down compose-logs compose-build compose-migrate

DB_URL ?= postgres://huser:huser@localhost:5432/huser?sslmode=disable

tidy:
	go mod tidy

run:
	go run ./...

build:
	go build -o bin/huser .

sqlc:
	sqlc generate

migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" down 1

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f app

compose-build:
	docker compose build

compose-migrate:
	docker compose run --rm migrate
