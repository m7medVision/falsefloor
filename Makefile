BASE_STACK = docker compose

ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: up down logs migrate seed up-cowrie up-beelzebub test build

up:
	$(BASE_STACK) up --build -d

down:
	$(BASE_STACK) --profile tools --profile cowrie --profile beelzebub down --remove-orphans

logs:
	$(BASE_STACK) logs -f

migrate:
	$(BASE_STACK) run --rm migrate

seed:
	$(BASE_STACK) --profile tools run --rm seed

up-cowrie:
	$(BASE_STACK) --profile cowrie up --build -d

up-beelzebub:
	$(BASE_STACK) --profile beelzebub up --build -d

test:
	go test -race ./...

build:
	go build ./...
