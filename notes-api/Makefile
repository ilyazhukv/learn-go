APP_NAME := notes-api
BUILD_DIR := bin

all: build

run:
	@go run ./cmd/server

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

test:
	@go test -race ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

clean:
	rm -rf bin

.PHONY: all run build test fmt vet clean
