.PHONY: build run test lint swagger up down restart logs migrate clean

BINARY = bin/server

## build: compile the server binary
build:
	go build -o $(BINARY) ./cmd/server

## run: build and run the server locally
run: build
	./$(BINARY)

## test: run all tests
test:
	go test ./... -v -count=1

## lint: run go vet
lint:
	go vet ./...

## swagger: regenerate Swagger docs (requires swag: go install github.com/swaggo/swag/cmd/swag@latest)
swagger:
	swag init -g cmd/server/main.go --output docs

## up: start all docker compose services
up:
	docker compose up --build -d

## down: stop and remove all docker compose services
down:
	docker compose down

## restart: rebuild and restart all services
restart: down up

## logs: follow logs from all services (api only: make logs s=api)
logs:
	docker compose logs -f $(s)

## migrate: run database migrations inside docker compose
migrate:
	docker compose run --rm migrate

## clean: remove binary and docker volumes
clean:
	rm -rf bin/
	docker compose down -v
