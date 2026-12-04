.PHONY: dev web web-dev test vet lint fmt check snapshot clean help

# Extra flags for the app, e.g. make dev ARGS="-target 1.1.1.1 -interval 500"
ARGS ?=

help: ## Show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

dev: web ## Build the dashboard, then run the app from source; logs go to ./logs
	go run . -logdir logs $(ARGS)

web: ## Build the dashboard (web/) into internal/server/dist; needs Node and pnpm
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

web-dev: ## Dashboard with hot reload at http://localhost:5173 (run make dev alongside)
	pnpm --dir web dev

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
	find internal/server/dist -mindepth 1 ! -name .gitkeep -delete
