BINARY := bin/dot
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
  -X github.com/enes-ea/dot/internal/version.Version=$(VERSION) \
  -X github.com/enes-ea/dot/internal/version.Commit=$(COMMIT) \
  -X github.com/enes-ea/dot/internal/version.Date=$(DATE)
PREFIX ?= $(HOME)/.local

.PHONY: build install test fmt vet clean

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/dot

install: build
	install -Dm755 $(BINARY) $(PREFIX)/bin/dot

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -rf bin
