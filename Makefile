GO ?= go

VERSION := $(shell grep 'Version.*=' internal/version/version.go | head -1 | cut -d'"' -f2)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X github.com/luizvarela/cwt-cli/internal/version.Version=$(VERSION) \
           -X github.com/luizvarela/cwt-cli/internal/version.GitCommit=$(GIT_COMMIT) \
           -X github.com/luizvarela/cwt-cli/internal/version.BuildDate=$(BUILD_DATE)

.PHONY: build install test lint clean

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/cwt ./cmd/cwt

install:
	$(GO) install -ldflags "$(LDFLAGS)" ./cmd/cwt

test:
	$(GO) test ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/ dist/
