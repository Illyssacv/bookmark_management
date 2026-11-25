APP_NAME := bookmark-management
MAIN_PKG := ./cmd/api
BIN_DIR  := bin
# regex on coverage profile lines left out of the report: generated mocks, swagger docs, main
COVERAGE_EXCLUDE := /internal/mocks/|/docs/|/cmd/

ifeq ($(OS),Windows_NT)
	BINARY := $(BIN_DIR)/$(APP_NAME).exe
else
	BINARY := $(BIN_DIR)/$(APP_NAME)
endif

.PHONY: install fmt vet test test-cover build run clean swagger dev-run

install:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./... -coverpkg=./... -covermode=atomic -p 1 -coverprofile=coverage.tmp
	grep -vE "$(COVERAGE_EXCLUDE)" coverage.tmp > coverage.out
	go tool cover -html=coverage.out -o coverage.html
test-cover:
	go test -v -cover ./...

build:
	go build -o $(BINARY) $(MAIN_PKG)

run:
	go run $(MAIN_PKG)

clean:
	go clean
ifeq ($(OS),Windows_NT)
	if exist $(BIN_DIR) rmdir /s /q $(BIN_DIR)
else
	rm -rf $(BIN_DIR)
endif

mock:
	mockery

swagger:
	swag init -g cmd/api/main.go

dev-run: swagger run

