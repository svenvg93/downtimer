.PHONY: dev test vet fmt snapshot clean help

# Extra flags for the app, e.g. make dev ARGS="-target 1.1.1.1 -interval 500"
ARGS ?=

help: ## Show this help
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

dev: ## Run the app from source (no build); logs go to ./logs
	cd src && go run . -logdir ../logs $(ARGS)

test: ## Run the tests
	cd src && go test ./...

vet: ## Run go vet
	cd src && go vet ./...

fmt: ## Format the Go source
	cd src && gofmt -w .

snapshot: ## Local release build with GoReleaser (writes to dist/)
	goreleaser release --snapshot --clean

clean: ## Remove build output and logs
	rm -rf dist logs
