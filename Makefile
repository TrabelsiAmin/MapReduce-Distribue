.PHONY: help build run-master run-worker test clean docker-build docker-up docker-down deps

# Variables
MASTER_BIN=master.exe
WORKER_BIN=worker.exe
GO=go
GOFMT=gofmt
GOVET=go vet

help:
	@echo "MapReduce Distributed System - Available Commands:"
	@echo ""
	@echo "  make build          - Build master and worker executables"
	@echo "  make run-master     - Run master (files= input/input1.txt,input/input2.txt nreduce=2)"
	@echo "  make run-worker     - Run worker (id=worker1 master=localhost:1234)"
	@echo "  make test           - Run all tests"
	@echo "  make coverage       - Generate test coverage report"
	@echo "  make clean          - Remove build artifacts and temporary files"
	@echo "  make fmt            - Format code with gofmt"
	@echo "  make vet            - Run go vet for code analysis"
	@echo "  make lint           - Run linting checks"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start services with docker-compose"
	@echo "  make docker-down    - Stop docker-compose services"
	@echo "  make deps           - Download dependencies"

build:
	@echo "Building master and worker..."
	$(GO) build -o $(MASTER_BIN) ./cmd/master
	$(GO) build -o $(WORKER_BIN) ./cmd/worker
	@echo "Build complete: $(MASTER_BIN), $(WORKER_BIN)"

run-master: build
	@echo "Starting master..."
	./$(MASTER_BIN) -job testjob -files input/input1.txt,input/input2.txt -nreduce 2

run-worker: build
	@echo "Starting worker..."
	./$(WORKER_BIN) -id worker1 -master localhost:1234

test:
	@echo "Running tests..."
	$(GO) test -v ./tests -timeout 30s

coverage:
	@echo "Generating coverage report..."
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

vet:
	@echo "Running go vet..."
	$(GOVET) ./...

lint: fmt vet
	@echo "Linting complete"

clean:
	@echo "Cleaning up..."
	@rm -f $(MASTER_BIN) $(WORKER_BIN)
	@rm -f mrtmp.*
	@rm -f *.log
	@rm -f coverage.out coverage.html
	@echo "Cleanup complete"

deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies updated"

docker-build:
	@echo "Building Docker image..."
	docker build -t mapreduce:latest .
	@echo "Docker image built: mapreduce:latest"

docker-up: docker-build
	@echo "Starting Docker services..."
	docker-compose up -d
	@echo "Services running..."

docker-down:
	@echo "Stopping Docker services..."
	docker-compose down
	@echo "Services stopped"

all: clean deps lint build test
	@echo "All tasks completed successfully!"
