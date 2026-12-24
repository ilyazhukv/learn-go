# Copyright (c) 2026 Hayes
# SPDX-License-Identifier: MIT

APP_NAME := notes-api
APP_VERSION := dev
BUILD_DIR := bin

all: build

run:
	@go run ./cmd/server

build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "-X main.version=$(APP_VERSION)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

test:
	@go test -race ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

clean:
	rm -rf bin

.PHONY: all run build test fmt vet clean
