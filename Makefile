.PHONY: all build up down test-go test-python lint-go lint-python

all: build up

build:
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

test-go:
	cd gateway && go test -v ./...

test-python:
	cd rag_service && pytest -v

lint-go:
	cd gateway && golangci-lint run

lint-python:
	cd rag_service && flake8 .
