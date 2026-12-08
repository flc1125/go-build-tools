# Copyright 2026 flc1125
# SPDX-License-Identifier: Apache-2.0

GO ?= go
TIMEOUT ?= 120
TOOLS_DIR := $(CURDIR)/.tools
GOEXE := $(shell $(GO) env GOEXE)

# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT_VERSION := v2.15.0

GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint$(GOEXE)

.DEFAULT_GOAL := check

.PHONY: check precommit ci fix fmt fmt-check tidy tidy-check build lint \
	test test-race install-check tools

check: fmt-check tidy-check lint test install-check
precommit ci: check

$(TOOLS_DIR):
	mkdir -p "$@"

$(GOLANGCI_LINT): Makefile | $(TOOLS_DIR)
	GOBIN="$(TOOLS_DIR)" $(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

tools: $(GOLANGCI_LINT)

fix: $(GOLANGCI_LINT)
	$(GO) fmt ./...
	$(GO) mod tidy
	"$(GOLANGCI_LINT)" run --fix

fmt:
	$(GO) fmt ./...

fmt-check:
	@files=$$(gofmt -l cmd internal); \
	if [ -n "$$files" ]; then echo "Unformatted Go files:"; echo "$$files"; exit 1; fi

tidy:
	$(GO) mod tidy

tidy-check:
	$(GO) mod tidy -diff

build:
	$(GO) build ./cmd/...

lint: tools
	"$(GOLANGCI_LINT)" run

test:
	$(GO) test -timeout $(TIMEOUT)s $(ARGS) ./...

test-race:
	$(MAKE) test ARGS=-race

install-check:
	$(GO) run ./internal/installcheck -go "$(GO)"
