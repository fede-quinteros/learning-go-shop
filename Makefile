.PHONY: build run dev lint migrate-up migrate-down help docs-generate graph-generate

help:
	@echo "Makefile commands:"
	@echo "  build          Build the application"
	@echo "  run            Run the application"
	@echo "  dev            Run the application in development mode"
	@echo "  lint           Run golangci-lint"
	@echo "  format         Format the code and rearrange imports"
	@echo "  migrate-up     Run database migrations up"
	@echo "  migrate-down   Run database migrations down"

build:
	@echo "Building all binaries..."
	go build -o bin/api ./cmd/api
	go build -o bin/notifier ./cmd/notifier

run:
	go run ./cmd/api

dev:
	go run ./cmd/api

lint: format
	golangci-lint run ./...

format:
	@gofmt -s -w .
	@goimports -w .

docs-generate:
	swag init -g ./cmd/api/main.go -o docs --parseDependency --parseInternal --exclude .git,docs,docker,db

migrate-up:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5432/ecommerce_shop?sslmode=disable" up

migrate-down:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5432/ecommerce_shop?sslmode=disable" down

docker-up:
	docker-compose -f docker/docker-compose.yml up -d

docker-down:
	docker-compose -f docker/docker-compose.yml down

graph-generate:
	go get github.com/99designs/gqlgen@v0.17.94
	go run github.com/99designs/gqlgen generate