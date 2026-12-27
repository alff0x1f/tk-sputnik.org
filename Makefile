REGISTRY ?= registry.lab.tk-sputnik.org
IMAGE    ?= sputnik-server
TAG      ?= latest

VERSION = $(shell git describe --always --dirty)
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

FULL_IMAGE = $(REGISTRY)/$(IMAGE):$(TAG)

.PHONY: db run generate format lint test build push build-push login

db:
	docker compose up -d --wait db

run: generate
	set -a && . ./.env && go run ./cmd/sputnik

generate:
	go tool templ generate

format:
	go tool templ fmt internal
	gofmt -w cmd internal static

lint:
	@test -z "$$(gofmt -l cmd internal static)" || { gofmt -l cmd internal static; exit 1; }
	$(GOLANGCI_LINT) run

test:
	go test -race ./...

build:
	docker build -t $(FULL_IMAGE) --platform linux/amd64 --build-arg VERSION=$(VERSION) .

push:
	docker push $(FULL_IMAGE)

build-push: build push

login:
	docker login $(REGISTRY)
