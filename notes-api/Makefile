APP_NAME := notes-api
APP_VERSION := -ldflags "-X main.version=0.1.0"
BUILD_DIR := bin

all: build

run:
	@go run ./cmd/server

build:
	@mkdir -p $(BUILD_DIR)
	go build $(APP_VERSION) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

test:
	@go test -race ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

clean:
	rm -rf bin

.PHONY: all run build test fmt vet clean
