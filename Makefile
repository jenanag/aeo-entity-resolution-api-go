.PHONY: build test lint fmt swagger run

APP_NAME := aeo-entity-resolution-api-go

build: swagger
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -func=coverage.out

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/server/main.go -o docs --parseInternal

run:
	go run ./cmd/server

