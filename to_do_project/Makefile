# All targets run from the to_do_project/ directory.
# Copy .env.example → .env and set DATABASE_URL before using db-* targets.

include .env
export

export PATH := $(PATH):$(HOME)/go/bin

BINARY       := bin/server
CMD          := ./cmd/server
COMPOSE      := docker-compose -f podman/compose.yml
MIGRATIONS   := migrations
DOCKER_HOST  := unix:///run/user/$(shell id -u)/podman/podman.sock
export DOCKER_HOST

.PHONY: all build run dev test lint generate \
        db-up db-down db-migrate db-rollback db-status db-reset \
        up down clean help

## ── Build ────────────────────────────────────────────────────────────────────

all: generate build

build: generate
	go build -o $(BINARY) $(CMD)

run: build
	./$(BINARY)

dev: generate
	go run $(CMD)

## ── Templates ────────────────────────────────────────────────────────────────

generate:
	templ generate

## ── Test & lint ──────────────────────────────────────────────────────────────

test:
	go test ./...

test-v:
	go test -v ./...

lint:
	golangci-lint run

vet:
	go vet ./...

## ── Database (local, no containers) ─────────────────────────────────────────

db-migrate:
	goose -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" up

db-rollback:
	goose -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" down

db-status:
	goose -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" status

db-reset: db-rollback db-migrate

## ── Containers ───────────────────────────────────────────────────────────────

db-up:
	$(COMPOSE) up -d db

up:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down

## ── Housekeeping ─────────────────────────────────────────────────────────────

clean:
	rm -f $(BINARY)

help:
	@grep -E '^[a-zA-Z_-]+:' Makefile | \
	  awk -F: '{printf "  %-16s\n", $$1}' | sort
