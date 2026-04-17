VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY_NAME=ottermq-mcp
BUILD_DIR=bin

build:
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags "-X main.version=$(VERSION)" -o ./$(BUILD_DIR)/$(BINARY_NAME) .

install: build
	@mkdir -p $(shell go env GOPATH)/bin
	@cp ./$(BUILD_DIR)/$(BINARY_NAME) $(shell go env GOPATH)/bin/$(BINARY_NAME)
	@echo "Installed $(BINARY_NAME) to $(shell go env GOPATH)/bin"

test:
	@go test ./... -v

lint:
	@golangci-lint run

clean:
	@rm -f $(BUILD_DIR)/$(BINARY_NAME)

.PHONY: build install test lint clean
