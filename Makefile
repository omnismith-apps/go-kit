.PHONY: all fmt vet lint test test-race tidy

all: fmt vet lint test ## Full local gate (same as CI)

test: ## Unit tests
	go test ./...

test-race: ## Unit tests with the race detector and coverage
	go test -race -coverprofile=coverage.out -covermode=atomic ./...

lint: ## golangci-lint (install: https://golangci-lint.run/docs/welcome/install/)
	golangci-lint run ./...

vet: ## go vet
	go vet ./...

fmt: ## gofmt check (fails on unformatted files)
	@out=$$(gofmt -l . 2>/dev/null); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

tidy: ## go mod tidy and verify
	go mod tidy
	go mod verify
