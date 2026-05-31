CSV_PATH ?= ./sample-transactions.csv
YEAR ?= 2020
MONTH ?= 5
LIMIT ?= 5

.PHONY: run run-cli build build-cli test lint tidy

run:
	go run ./cmd/api --transactions-csv-path "$(CSV_PATH)"

run-cli:
	go run ./cmd/top-spenders --input "$(CSV_PATH)" --year "$(YEAR)" --month "$(MONTH)" --limit "$(LIMIT)"

build:
	go build -o bin/api ./cmd/api

build-cli:
	go build -o bin/top-spenders ./cmd/top-spenders

test:
	go test ./...

lint:
	golangci-lint run

tidy:
	go mod tidy
