# Copyright 2026 flc1125
# SPDX-License-Identifier: Apache-2.0

GO ?= go
TIMEOUT ?= 120
GOLANGCI_LINT := GOWORK=off $(GO) tool -modfile=internal/tools/go.mod golangci-lint

.DEFAULT_GOAL := check

.PHONY: check fix tidy tidy-check build lint test test-race install-check

check: tidy-check lint test install-check

fix: tidy
	$(GOLANGCI_LINT) run --fix

tidy:
	$(GO) mod tidy
	$(GO) -C internal/tools mod tidy

tidy-check:
	$(GO) mod tidy -diff
	$(GO) -C internal/tools mod tidy -diff

build:
	$(GO) build ./cmd/...

lint:
	$(GOLANGCI_LINT) run

test:
	$(GO) test -timeout $(TIMEOUT)s $(ARGS) ./...

test-race:
	$(MAKE) test ARGS=-race

install-check:
	$(GO) run ./internal/installcheck -go "$(GO)"
