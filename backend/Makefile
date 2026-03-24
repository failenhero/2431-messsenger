.PHONY: build test lint migrate-up migrate-down docker-up docker-down

build:
	go build -o bin/api ./cmd/api
	go build -o bin/messaging ./cmd/messaging
	go build -o bin/push ./cmd/push

test:
	go test ./... -v -race -count=1

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

docker-up:
	docker compose up -d

docker-down:
	docker compose down
