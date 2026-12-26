# Copyright (c) 2026 Hayes
# SPDX-License-Identifier: MIT

APP_NAME := loadgen
BUILD_DIR := bin

URL ?= http://127.0.0.1:8080
NUMBER ?= 5
CONCURRENCY ?= 1

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/loadgen

run:
	@go run ./... -url $(URL) -number $(NUMBER) -concurrency $(CONCURRENCY)

test:
	@go test -race ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

clean:
	rm -rf $(BUILD_DIR)

.PHONY: all build run test fmt vet clean
