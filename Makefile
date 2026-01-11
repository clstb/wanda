.PHONY: build test install clean fmt fmt-check vet lint vuln check setup-tools help run-example

# Default target shows help
.DEFAULT_GOAL := help

## Build the wanda binary
build:
	@echo "Building wanda..."
	@go build -o wanda ./cmd/wanda
	@echo "✓ Build complete: ./wanda"

## Run all tests with coverage
test:
	@echo "Running tests with race detector..."
	@go test -v -race -timeout=180s -coverprofile=coverage.txt -covermode=atomic ./...
	@echo "✓ Tests complete"

## Run tests and show coverage report
test-coverage: test
	@echo "Generating coverage report..."
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "✓ Coverage report: coverage.html"

## Install the binary to GOPATH/bin
install:
	@echo "Installing wanda..."
	@go install ./cmd/wanda
	@echo "✓ Installed to $(shell go env GOPATH)/bin/wanda"

## Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f wanda coverage.txt coverage.html
	@rm -rf examples/library_usage/library_usage
	@go clean
	@echo "✓ Clean complete"

## Format code with goimports (includes gofmt)
fmt:
	@echo "Formatting code..."
	@goimports -w .
	@echo "✓ Code formatted"

## Check if code is formatted (CI-friendly)
fmt-check:
	@echo "Checking code formatting..."
	@test -z "$$(goimports -l .)" || (echo "Code not formatted. Run 'make fmt'" && goimports -l . && exit 1)
	@echo "✓ Code is properly formatted"

## Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...
	@echo "✓ Vet complete"

## Run staticcheck directly
staticcheck:
	@echo "Running staticcheck..."
	@staticcheck ./...
	@echo "✓ Staticcheck complete"

## Run golangci-lint (includes staticcheck)
lint:
	@echo "Running golangci-lint..."
	@golangci-lint run
	@echo "✓ Lint complete"

## Run vulnerability check
vuln:
	@echo "Running vulnerability check..."
	@govulncheck ./...
	@echo "✓ No vulnerabilities found"

## Run all checks (format, vet, lint, vuln, test)
check: fmt-check vet lint vuln test
	@echo ""
	@echo "✓✓✓ All checks passed! ✓✓✓"

## Setup development tools automatically
setup-tools:
	@echo "Setting up development tools..."
	@echo "Installing goimports..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Installing staticcheck..."
	@go install honnef.co/go/tools/cmd/staticcheck@latest
	@echo "Installing golangci-lint..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Installing govulncheck..."
	@go install golang.org/x/vuln/cmd/govulncheck@latest
	@echo ""
	@echo "✓ All tools installed successfully!"
	@echo ""
	@echo "Installed tools:"
	@echo "  - goimports:     $(shell which goimports)"
	@echo "  - staticcheck:   $(shell which staticcheck)"
	@echo "  - golangci-lint: $(shell which golangci-lint)"
	@echo "  - govulncheck:   $(shell which govulncheck)"

## Run the program with an example file
run-example:
	@if [ -f examples/small_tree.json ]; then \
		go run ./cmd/wanda visualize --file examples/small_tree.json; \
	else \
		echo "Example file not found. Create examples/small_tree.json first."; \
	fi

## Show this help message
help:
	@echo "Wanda Development Makefile"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@sed -n 's/^##//p' Makefile | column -t -s ':' | sed 's/^/ /'
	@echo ""
	@echo "First time setup: make setup-tools"
	@echo "Full check:       make check"
