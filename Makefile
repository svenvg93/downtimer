.PHONY: dev run web skills test vet lint fmt check snapshot clean help

# Extra flags for the app, e.g. make dev ARGS="-target 1.1.1.1 -interval 500"
ARGS ?=
# Port of the app's API and built-in dashboard; the dev dashboard proxies to it.
PORT ?= 8787
# make dev OPEN= starts without opening a browser.
OPEN ?= --open

help: ## Show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

# Installed by make skills; make dev installs them first if they are missing.
SKILLS := .agents/skills/shadcn/SKILL.md

skills: ## Install the AI coding agent skills for this project (shadcn/ui)
	npx skills add shadcn-ui/ui --skill shadcn

$(SKILLS):
	$(MAKE) skills

dev: | $(SKILLS) ## Run the app with a hot-reloading dashboard at http://localhost:5173; logs go to ./logs
	pnpm --dir web install --frozen-lockfile
	go build -o dist/dev/downtimer .
	@# The app runs in the background, Vite in front; Ctrl+C stops both.
	@dist/dev/downtimer -logdir logs -port $(PORT) -no-browser $(ARGS) & app=$$!; \
	trap 'kill $$app 2>/dev/null; wait $$app' EXIT INT TERM; \
	DOWNTIMER_PORT=$(PORT) pnpm --dir web dev $(OPEN)

run: web ## Build the dashboard into the app and run it like a release (http://localhost:8787)
	go run . -logdir logs -port $(PORT) $(ARGS)

web: ## Build the dashboard (web/) into internal/server/dist; needs Node and pnpm
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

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
