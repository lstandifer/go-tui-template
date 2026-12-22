# Makefile for this application.
#
# Works on Linux, macOS, and Windows (Git Bash / WSL / MSYS2). On plain
# PowerShell, run the underlying `go` commands directly — see the README.

# The main package lives at the module root (cobra-cli layout); commands live
# in ./cmd as package cmd.
PKG     := .
# Binary name: the module's last path element, ignoring a /vN major-version
# suffix. Derived rather than hard-coded so a rename only touches go.mod and
# buildinfo.AppName — keep those two in agreement.
BINARY  := $(shell go list -m | sed -E 's#(/v[0-9]+)?$$##; s#.*/##')
BIN_DIR := bin

# The version is the git tag the build is made from, stamped into main.version
# at link time: v1.2.3 on a tag, v1.2.3-4-gabc1234(-dirty) after one. A release
# build must run from a tagged checkout with its tags fetched. The commit and
# build time need no flags: Go embeds the VCS state itself.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

LDFLAGS := -s -w -X main.version=$(VERSION)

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
