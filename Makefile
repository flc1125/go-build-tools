# Copyright 2026 flc1125
# SPDX-License-Identifier: Apache-2.0

GO ?= go
TIMEOUT ?= 120
export GOWORK := off
TOOLS_DIR := $(CURDIR)/.tools
GOEXE := $(shell $(GO) env GOEXE)

# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT_VERSION := v2.15.0
# renovate: datasource=go depName=github.com/client9/misspell
MISSPELL_VERSION := v0.3.4
# renovate: datasource=go depName=golang.org/x/vuln
GOVULNCHECK_VERSION := v1.10.0

GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint$(GOEXE)
MISSPELL := $(TOOLS_DIR)/misspell$(GOEXE)
GOVULNCHECK := $(TOOLS_DIR)/govulncheck$(GOEXE)
ALL_DOCS := $(shell find . -type f -name '*.md' ! -path './.git/*' ! -path './.tools/*' | sort)

.DEFAULT_GOAL := check

.PHONY: check precommit ci fix fmt fmt-check tidy tidy-check build vet lint \
	test test-race license-check install-check tools

check: fmt-check tidy-check vet lint test license-check install-check
precommit ci: check

$(TOOLS_DIR):
	mkdir -p "$@"

$(GOLANGCI_LINT): Makefile | $(TOOLS_DIR)
	GOBIN="$(TOOLS_DIR)" $(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(MISSPELL): Makefile | $(TOOLS_DIR)
	GOBIN="$(TOOLS_DIR)" $(GO) install github.com/client9/misspell/cmd/misspell@$(MISSPELL_VERSION)

$(GOVULNCHECK): Makefile | $(TOOLS_DIR)
	GOBIN="$(TOOLS_DIR)" $(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

tools: $(GOLANGCI_LINT) $(MISSPELL) $(GOVULNCHECK)

fix: $(GOLANGCI_LINT) $(MISSPELL)
	$(GO) fmt ./...
	$(GO) mod tidy
	"$(GOLANGCI_LINT)" run --fix
	"$(MISSPELL)" -w $(ALL_DOCS)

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

vet:
	$(GO) vet ./...

lint: tools
	"$(GOLANGCI_LINT)" run
	"$(MISSPELL)" -error $(ALL_DOCS)
	"$(GOVULNCHECK)" ./...

test:
	$(GO) test -timeout $(TIMEOUT)s $(ARGS) ./...

test-race:
	$(MAKE) test ARGS=-race

license-check:
	@missing=$$(find cmd internal -type f -name '*.go' -exec \
		awk 'NR <= 3 && /Copyright The OpenTelemetry Authors|Copyright 2026 flc1125|generated|GENERATED/ { found=1 } END { if (!found) print FILENAME }' {} \;); \
	if [ -n "$$missing" ]; then echo "Missing license headers:"; echo "$$missing"; exit 1; fi

install-check:
	$(GO) run ./internal/installcheck -go "$(GO)"
