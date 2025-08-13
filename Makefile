.PHONY: build run test clean deps docker-build docker-run docker-compose-up docker-compose-down

APP_NAME := authorizer
BUILD_DIR := build
DOCKER_IMAGE := $(APP_NAME):latest

build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) ./src/cmd/authorizer

run: build
	@echo "Running $(APP_NAME)..."
	@./$(BUILD_DIR)/$(APP_NAME)

test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

test-integration:
	@echo "Running integration tests..."
	@go test -v -race -tags=integration ./tests/integration/...

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@go clean

lint:
	@echo "Running linter..."
	@golangci-lint run

format:
	@echo "Formatting code..."
	@go fmt ./...

docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

docker-run: docker-build
	@echo "Running Docker container..."
	@docker run --rm -p 8080:8080 -p 9090:9090 $(DOCKER_IMAGE)

docker-compose-up:
	@echo "Starting services with Docker Compose..."
	@docker-compose up -d

docker-compose-down:
	@echo "Stopping services with Docker Compose..."
	@docker-compose down

docker-compose-logs:
	@echo "Showing logs..."
	@docker-compose logs -f

create-topics:
	@echo "Creating Kafka topics..."
	@docker exec authorizer-kafka kafka-topics --bootstrap-server localhost:9092 --create --topic transactions.money-movement --partitions 3 --replication-factor 1 --if-not-exists
	@docker exec authorizer-kafka kafka-topics --bootstrap-server localhost:9092 --create --topic transactions.money-movement-authorized --partitions 3 --replication-factor 1 --if-not-exists
	@docker exec authorizer-kafka kafka-topics --bootstrap-server localhost:9092 --create --topic transactions.money-movement-rejected --partitions 3 --replication-factor 1 --if-not-exists
	@docker exec authorizer-kafka kafka-topics --bootstrap-server localhost:9092 --create --topic transactions.money-movement-reversed --partitions 3 --replication-factor 1 --if-not-exists

setup-dev: docker-compose-up create-topics
	@echo "Development environment setup complete!"

help:
	@echo "Available targets:"
	@echo "  build              - Build the application"
	@echo "  run                - Build and run the application"
	@echo "  test               - Run unit tests"
	@echo "  test-integration   - Run integration tests"
	@echo "  deps               - Download and tidy dependencies"
	@echo "  clean              - Clean build artifacts"
	@echo "  lint               - Run linter"
	@echo "  format             - Format code"
	@echo "  docker-build       - Build Docker image"
	@echo "  docker-run         - Build and run Docker container"
	@echo "  docker-compose-up  - Start services with Docker Compose"
	@echo "  docker-compose-down- Stop services with Docker Compose"
	@echo "  docker-compose-logs- Show Docker Compose logs"
	@echo "  create-topics      - Create Kafka topics"
	@echo "  setup-dev          - Setup development environment"
	@echo "  help               - Show this help message"