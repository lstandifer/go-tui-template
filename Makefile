# Makefile for this application.
#
# Works on Linux, macOS, and Windows (Git Bash / WSL / MSYS2). On plain
# PowerShell, run the underlying `go` commands directly — see the README.

# The main package lives at the module root (cobra-cli layout); commands live
# in ./cmd as package cmd.
PKG     := .
MODULE  := $(shell go list -m)
# Binary name: the module's last path element, ignoring a /vN major-version
# suffix. Derived rather than hard-coded so a rename only touches go.mod and
# buildinfo.AppName — keep those two in agreement.
BINARY  := $(shell go list -m | sed -E 's#(/v[0-9]+)?$$##; s#.*/##')
BIN_DIR := bin

# Version metadata, injected into internal/buildinfo at link time.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X $(MODULE)/internal/buildinfo.Version=$(VERSION) \
	-X $(MODULE)/internal/buildinfo.Commit=$(COMMIT) \
	-X $(MODULE)/internal/buildinfo.Date=$(DATE)

# Add .exe on Windows so `make build` produces a runnable file there too.
ifeq ($(OS),Windows_NT)
	EXT := .exe
else
	EXT :=
endif

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the binary into bin/
	@mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY)$(EXT) $(PKG)

.PHONY: run
run: ## Run the application (launches the TUI)
	go run $(PKG)

.PHONY: install
install: ## Install the binary into $GOPATH/bin
	go install -trimpath -ldflags '$(LDFLAGS)' $(PKG)

.PHONY: test
test: ## Run tests
	go test -race ./...

.PHONY: cover
cover: ## Run tests and open an HTML coverage report
	go test -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html
	@echo "wrote coverage.html"

.PHONY: lint
lint: ## Run golangci-lint (install: https://golangci-lint.run/welcome/install/)
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format the code
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: tidy
tidy: ## Tidy and verify go.mod / go.sum
	go mod tidy
	go mod verify

.PHONY: check
check: fmt vet test ## Format, vet, and test — run this before pushing

.PHONY: clean
clean: ## Remove build and coverage artifacts
	rm -rf $(BIN_DIR) dist coverage.txt coverage.html
