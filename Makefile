# Copyright 2026 flc1125
# SPDX-License-Identifier: Apache-2.0

GO ?= go
TIMEOUT ?= 120
GOLANGCI_LINT := GOWORK=off $(GO) tool -modfile=internal/tools/go.mod golangci-lint

.DEFAULT_GOAL := check

.PHONY: check precommit ci fix fmt fmt-check tidy tidy-check build lint \
	test test-race install-check tools

check: fmt-check tidy-check lint test install-check
precommit ci: check

tools:
	$(GOLANGCI_LINT) version

fix: fmt tidy
	$(GOLANGCI_LINT) run --fix

fmt:
	$(GO) fmt ./...

fmt-check:
	@files=$$(gofmt -l cmd internal); \
	if [ -n "$$files" ]; then echo "Unformatted Go files:"; echo "$$files"; exit 1; fi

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
