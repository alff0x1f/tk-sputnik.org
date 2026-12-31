REGISTRY ?= registry.lab.tk-sputnik.org
IMAGE    ?= sputnik-server
TAG      ?= latest

VERSION = $(shell git describe --always --dirty)
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

FULL_IMAGE = $(REGISTRY)/$(IMAGE):$(TAG)

.PHONY: db run generate format lint test build push build-push login phpbb-copy phpbb-images phpbb-trial phpbb-import wordpress-copy wordpress-trial wordpress-import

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

# Tests create a temporary schema in this database and drop it.
test: export TEST_DATABASE_URL ?= postgres://sputnik:sputnik@127.0.0.1:5433/sputnik_server?sslmode=disable
test:
	go test -race ./...

build:
	docker build -t $(FULL_IMAGE) --platform linux/amd64 --build-arg VERSION=$(VERSION) .

push:
	docker push $(FULL_IMAGE)

build-push: build push

login:
	docker login $(REGISTRY)

# Copies the old forum from its MySQL container into the schema «phpbb» of the local database.
phpbb-copy:
	set -a && . ./.env && go run ./cmd/phpbb-copy

# Downloads the pictures of the old posts from other servers into «phpbb-files». It gets only what is missing.
phpbb-images:
	set -a && . ./.env && go run ./cmd/phpbb-images

# Prints the report of a full import, but saves nothing.
phpbb-trial:
	set -a && . ./.env && go run ./cmd/phpbb-import -trial

phpbb-import:
	set -a && . ./.env && go run ./cmd/phpbb-import

# Copies the old club site from its MySQL container into the schema «wordpress» of the local database and saves the images.
wordpress-copy:
	set -a && . ./.env && go run ./cmd/wordpress-copy

# Prints the report of a full import, but saves nothing.
wordpress-trial:
	set -a && . ./.env && go run ./cmd/wordpress-import -trial

wordpress-import:
	set -a && . ./.env && go run ./cmd/wordpress-import
