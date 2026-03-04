# Makefile for Kafka Practice Project
# Provides convenient commands for running and managing services

# Colors for output
GREEN = \033[0;32m
YELLOW = \033[0;33m
BLUE = \033[0;34m
NC = \033[0m # No Color

# Default target
.DEFAULT_GOAL := help

##@ Kafka Management

# Start Kafka and related services
kafka-up:
	@echo "$(GREEN)Starting Kafka and related services...$(NC)"
	docker compose up -d
	@echo "$(GREEN)Kafka started successfully!$(NC)"
	@echo "$(BLUE)Kafka UI available at: http://localhost:8080$(NC)"

# Stop Kafka and related services
kafka-down:
	@echo "$(YELLOW)Stopping Kafka and related services...$(NC)"
	docker compose down

# Check Kafka service status
kafka-status:
	@echo "$(BLUE)Checking Kafka services...$(NC)"
	@docker compose ps

# View Kafka logs
kafka-logs:
	docker compose logs -f kafka

# View Kafka UI logs
kafka-ui-logs:
	docker compose logs -f kafka-ui

# Restart Kafka
kafka-restart:
	$(MAKE) kafka-down
	$(MAKE) kafka-up

##@ Service Management

# Run Order Service
run-order:
	@echo "$(GREEN)Starting Order Service on port 8081...$(NC)"
	cd order-service && go run main.go

# Run Payment Service
run-payment:
	@echo "$(GREEN)Starting Payment Service on port 8082...$(NC)"
	cd payment-service && go run main.go

# Run both services (requires Kafka to be running)
run-all: kafka-up
	@echo "$(GREEN)Starting all services...$(NC)"
	@echo "$(YELLOW)Starting Order Service in background...$(NC)"
	cd order-service && go run main.go &
	@echo "$(YELLOW)Starting Payment Service in background...$(NC)"
	cd payment-service && go run main.go &
	@echo "$(GREEN)All services started!$(NC)"
	@echo "$(BLUE)Order Service: http://localhost:8081$(NC)"
	@echo "$(BLUE)Payment Service: http://localhost:8082$(NC)"
	@echo "$(BLUE)Kafka UI: http://localhost:8080$(NC)"

# Stop all running services
stop-all:
	@echo "$(YELLOW)Stopping all services...$(NC)"
	@pkill -f "go run main.go" || true
	@echo "$(GREEN)Services stopped!$(NC)"

##@ Build Commands

# Build both services
build:
	@echo "$(GREEN)Building Order Service...$(NC)"
	cd order-service && go build -o order-service main.go
	@echo "$(GREEN)Building Payment Service...$(NC)"
	@cd payment-service && go build -o payment-service main.go
	@echo "$(GREEN)Build complete!$(NC)"

# Build Order Service only
build-order:
	@echo "$(GREEN)Building Order Service...$(NC)"
	cd order-service && go build -o order-service main.go

# Build Payment Service only
build-payment:
	@echo "$(GREEN)Building Payment Service...$(NC)"
	cd payment-service && go build -o payment-service main.go

##@ Development

# Install dependencies for Order Service
deps-order:
	@echo "$(GREEN)Installing Order Service dependencies...$(NC)"
	cd order-service && go mod tidy
	cd order-service && go mod download

# Install dependencies for Payment Service
deps-payment:
	@echo "$(GREEN)Installing Payment Service dependencies...$(NC)"
	cd payment-service && go mod tidy
	cd payment-service && go mod download

# Install all dependencies
deps: deps-order deps-payment
	@echo "$(GREEN)All dependencies installed!$(NC)"

# Run tests for Order Service
test-order:
	cd order-service && go test -v ./...

# Run tests for Payment Service
test-payment:
	cd payment-service && go test -v ./...

# Run all tests
test: test-order test-payment

##@ Cleanup

# Clean build artifacts and databases
clean:
	@echo "$(YELLOW)Cleaning up build artifacts and databases...$(NC)"
	@rm -f order-service/order-service
	@rm -f payment-service/payment-service
	@rm -f order-service/*.db
	@rm -f payment-service/*.db
	@echo "$(GREEN)Clean complete!$(NC)"

# Deep clean (includes Docker volumes)
deep-clean: clean
	@echo "$(YELLOW)Stopping Kafka and removing volumes...$(NC)"
	docker compose down -v
	@echo "$(GREEN)Deep clean complete!$(NC)"

##@ Utility

# Show help
help:
	@echo ""
	@echo "$(BLUE)Kafka Practice Project - Makefile Commands$(NC)"
	@echo ""
	@echo "$(GREEN)Kafka Management:$(NC)"
	@echo "  make kafka-up          Start Kafka and related services"
	@echo "  make kafka-down        Stop Kafka and related services"
	@echo "  make kafka-status      Check Kafka service status"
	@echo "  make kafka-logs        View Kafka logs"
	@echo "  make kafka-restart    Restart Kafka"
	@echo ""
	@echo "$(GREEN)Service Management:$(NC)"
	@echo "  make run-order         Run Order Service (port 8081)"
	@echo "  make run-payment      Run Payment Service (port 8082)"
	@echo "  make run-all          Run all services including Kafka"
	@echo "  make stop-all         Stop all running services"
	@echo ""
	@echo "$(GREEN)Build Commands:$(NC)"
	@echo "  make build             Build both services"
	@echo "  make build-order       Build Order Service only"
	@echo "  make build-payment    Build Payment Service only"
	@echo ""
	@echo "$(GREEN)Development:$(NC)"
	@echo "  make deps              Install all dependencies"
	@echo "  make test              Run all tests"
	@echo "  make test-order        Run Order Service tests"
	@echo "  make test-payment      Run Payment Service tests"
	@echo ""
	@echo "$(GREEN)Cleanup:$(NC)"
	@echo "  make clean             Remove build artifacts and databases"
	@echo "  make deep-clean       Full cleanup including Docker volumes"
	@echo ""
	@echo "$(GREEN)Utility:$(NC)"
	@echo "  make help             Show this help message"
	@echo ""
	@echo "$(BLUE)Quick Start:$(NC)"
	@echo "  1. make kafka-up       # Start Kafka"
	@echo "  2. make run-order     # Start Order Service"
	@echo "  3. make run-payment   # Start Payment Service"
	@echo ""

#pushing

push:
	@echo "$(GREEN)Pushing code to GitHub...$(NC)"
	@git add .
	@git commit -m "$(m)"
	@git push
	@echo "$(GREEN)Code pushed successfully!$(NC)"