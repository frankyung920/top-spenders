# Top Spenders

A Go service and CLI for identifying the top card spenders for a given month.

The initial data source is `sample-transactions.csv`. The top-spenders logic depends on a `TransactionSource` interface, so the CSV source can later be replaced by a database-backed implementation without changing the API, CLI, or ranking logic.

## Structure

```text
cmd/api/             HTTP service entrypoint
cmd/top-spenders/    CLI entrypoint
internal/config/     Environment configuration
internal/data/       Transaction data sources
internal/handlers/   HTTP handlers
internal/money/      Money formatting helpers
internal/router/     Router and middleware setup
internal/topspenders Top-spenders business logic
```

## Getting Started

Copy the example environment file:

```sh
cp .env.example .env
```

Install dependencies:

```sh
go mod tidy
```

## CLI Usage

Run the assessment directly from the command line:

```sh
make run-cli
```

This defaults to:

```sh
go run ./cmd/top-spenders --input "./sample-transactions.csv" --year "2020" --month "5" --limit "5"
```

Override values as needed:

```sh
make run-cli YEAR=2020 MONTH=8 LIMIT=5 CSV_PATH=./sample-transactions.csv
```

Or run the command directly:

```sh
go run ./cmd/top-spenders --input ./sample-transactions.csv --year 2020 --month 5 --limit 5
```

The CLI prints JSON containing the requested year/month, limit, and top spenders. Each spender includes fields useful for marketing and further data analysis: rank, first name, last name, email, total spend in GBP, formatted GBP spend, transaction count, and month.

## API Usage

Run the HTTP service:

```sh
make run
```

The API starts on `http://localhost:8080` by default and uses `CSV_PATH` as the transaction file:

```sh
make run CSV_PATH=./sample-transactions.csv
```

## Endpoints

- `GET /health`
- `GET /api/v1/top-spenders?year=2020&month=5&limit=5`

Example:

```sh
curl "http://localhost:8080/api/v1/top-spenders?year=2020&month=5&limit=5"
```

`limit` is optional and defaults to `5`.

## Checks

Run checks:

```sh
make test
make lint
```

## Configuration

| Variable                | Default                     | Description                  |
| ----------------------- | --------------------------- | ---------------------------- |
| `APP_ENV`               | `development`               | Application environment name |
| `PORT`                  | `8080`                      | HTTP server port             |
| `TRANSACTIONS_CSV_PATH` | `./sample-transactions.csv` | CSV data source path         |
| `READ_TIMEOUT`          | `5s`                        | HTTP read timeout            |
| `WRITE_TIMEOUT`         | `10s`                       | HTTP write timeout           |
| `IDLE_TIMEOUT`          | `60s`                       | HTTP idle timeout            |
| `SHUTDOWN_TIMEOUT`      | `10s`                       | Graceful shutdown timeout    |
