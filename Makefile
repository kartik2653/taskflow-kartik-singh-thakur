.PHONY: run build migrate-up migrate-down migrate-create

run:
	go run cmd/server/main.go

build:
	go build -o bin/taskflow cmd/server/main.go

include .env

DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

vet:
	go vet ./...

tidy:
	go mod tidy
