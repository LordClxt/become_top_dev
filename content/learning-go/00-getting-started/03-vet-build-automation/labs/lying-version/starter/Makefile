.DEFAULT_GOAL := build
.PHONY: fmt vet build

VERSION ?= dev
LDFLAGS := -X main.Version=$(VERSION)

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

build: vet
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/relay ./cmd/relay
