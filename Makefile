APP_NAME := bookmark-management
MAIN_PKG := ./cmd/api
BIN_DIR  := bin

ifeq ($(OS),Windows_NT)
	BINARY := $(BIN_DIR)/$(APP_NAME).exe
else
	BINARY := $(BIN_DIR)/$(APP_NAME)
endif

.PHONY: install fmt vet test test-cover build run clean

install:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test -v ./...

test-cover:
	go test -v -cover ./...

build:
	go build -o $(BINARY) $(MAIN_PKG)

run:
	go run $(MAIN_PKG)

clean:
	go clean
mock:
	mockery
ifeq ($(OS),Windows_NT)
	if exist $(BIN_DIR) rmdir /s /q $(BIN_DIR)
else
	rm -rf $(BIN_DIR)
endif
