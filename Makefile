.PHONY: dev test vet lint fmt check snapshot clean help

# Extra flags for the app, e.g. make dev ARGS="-target 1.1.1.1 -interval 500"
ARGS ?=

help: ## Show this help
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

dev: ## Run the app from source (no build); logs go to ./logs
	go run . -logdir logs $(ARGS)

test: ## Run the tests with the race detector
	go test -race ./...

vet: ## Run go vet (also for the Windows build)
	go vet ./...
	GOOS=windows go vet ./...

lint: ## Run golangci-lint (also for the Windows build)
	golangci-lint run ./...
	GOOS=windows golangci-lint run ./...

fmt: ## Format the Go source
	golangci-lint fmt ./...

check: vet lint test ## Everything CI runs

snapshot: ## Local release build with GoReleaser (writes to dist/)
	goreleaser release --snapshot --clean

clean: ## Remove build output and logs
	rm -rf dist logs
