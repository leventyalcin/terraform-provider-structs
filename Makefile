.PHONY: build test test-acc test-all cover lint lint-md clean install

BINARY := terraform-provider-structs
HOSTNAME := registry.terraform.io
NAMESPACE := leventyalcin
TYPE := structs
VERSION := 0.1.0
OS_ARCH := $(shell go env GOOS)_$(shell go env GOARCH)
INSTALL_DIR := ~/.terraform.d/plugins/$(HOSTNAME)/$(NAMESPACE)/$(TYPE)/$(VERSION)/$(OS_ARCH)

build:
	go build -o $(BINARY) .

## Unit tests only
test:
	go test ./internal/provider/ -v

## Acceptance tests (spins up real Terraform)
test-acc:
	TF_ACC=1 go test ./internal/provider/ -run 'TestAcc' -v -timeout 120s

## All tests
test-all:
	TF_ACC=1 go test ./internal/provider/ -v -timeout 120s

## Coverage (fails below COVER_MIN %)
COVER_MIN := 90
cover:
	TF_ACC=1 go test ./internal/provider/ -coverprofile=coverage.out -timeout 120s
	@go tool cover -func=coverage.out | awk -v min=$(COVER_MIN) '/^total:/ { sub("%","",$$3); print "coverage: " $$3 "%"; if ($$3+0 < min) { print "below " min "%"; exit 1 } }'

lint:
	go vet ./...

lint-md:
	markdownlint-cli2 "**/*.md"

## Install provider locally for dev use
install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY) $(INSTALL_DIR)/

clean:
	rm -f $(BINARY) coverage.out
	go clean -testcache
