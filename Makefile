# Aegis — build & developer tasks.
# Usage: make <target>. Run `make help` for the list.

BINARY      := aegis
PKG         := github.com/vengeance/aegis
CMD         := ./cmd/aegis
BIN_DIR     := bin

VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE        ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

GO          ?= go

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the aegis binary into ./bin
	@mkdir -p $(BIN_DIR)
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) $(CMD)

.PHONY: run
run: ## Run aegis (pass ARGS="...")
	$(GO) run -ldflags "$(LDFLAGS)" $(CMD) $(ARGS)

.PHONY: test
test: ## Run all tests with the race detector
	$(GO) test -race ./...

.PHONY: vet
vet: ## Run go vet
	$(GO) vet ./...

.PHONY: tidy
tidy: ## Sync go.mod/go.sum
	$(GO) mod tidy

.PHONY: fmt
fmt: ## Format the codebase
	$(GO) fmt ./...

.PHONY: check
check: vet test ## Vet + test

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BIN_DIR) dist
