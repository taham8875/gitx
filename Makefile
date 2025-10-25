# Makefile for Git implementation tests

.PHONY: test test-unit test-integration test-all clean build run

# Run all tests
test: test-all

# Run unit tests only
test-unit:
	go test ./commands/... ./object/... -v

# Run integration tests only
test-integration:
	go test -run TestFullWorkflow -v

# Run all tests
test-all:
	go test ./... -v

# Run tests with coverage
test-coverage:
	go test ./... -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Build the application
build:
	go build -o bin/gitx app/main.go

# Run the application
run:
	go run app/main.go

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Run tests in watch mode (requires entr)
test-watch:
	find . -name "*.go" | entr -c make test

# Help
help:
	@echo "Available targets:"
	@echo "  test          - Run all tests"
	@echo "  test-unit     - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  help          - Show this help"
