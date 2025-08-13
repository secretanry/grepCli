.PHONY: build test race coverage lint vet clean check install uninstall bench help dev prod

GOLINT=golint
GOLINT_PATH=$(shell go env GOPATH)/bin/golint

build:
	@echo "Building grepcli..."
	go build -o grepcli .
	@echo "Build complete!"

test:
	@echo "Running tests..."
	go test -v ./...

race:
	@echo "Running tests with race detection..."
	go test -race ./...

coverage:
	@echo "Running tests with coverage..."
	go test -cover ./...

lint:
	@echo "Installing golint if not present..."
	@if [ ! -f "$(GOLINT_PATH)" ]; then \
		echo "Installing golint..."; \
		go install golang.org/x/lint/golint@latest; \
	fi
	@echo "Running golint..."
	$(GOLINT_PATH) .
	@echo "Code quality checks passed!"

vet:
	@echo "Running govet..."
	go vet ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -f grepcli
	@echo "Clean complete!"

check: vet lint

install: build
	@echo "Installing grepcli..."
	sudo cp grepcli /usr/local/bin/
	@echo "Installation complete!"

uninstall:
	@echo "Uninstalling grepcli..."
	sudo rm -f /usr/local/bin/grepcli
	@echo "Uninstallation complete!"

bench:
	@echo "Running benchmarks..."
	go test -bench=. ./...

help:
	@echo "Available targets:"
	@echo "  build     - Build the binary"
	@echo "  test      - Run tests"
	@echo "  race      - Run tests with race detection"
	@echo "  coverage  - Run tests with coverage"
	@echo "  lint      - Run linter"
	@echo "  clean     - Clean build artifacts"
	@echo "  install   - Install binary system-wide"
	@echo "  uninstall - Uninstall binary"
	@echo "  bench     - Run benchmarks"
	@echo "  help      - Show this help message"

dev: lint test build
	@echo "Development workflow complete!"

prod: clean test race coverage build
	@echo "Production build complete!"
