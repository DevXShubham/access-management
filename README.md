# Access Management

Access Management is a Go service for managing tenants through a REST API backed by SQLite. It also exposes Prometheus metrics and writes OpenTelemetry output to logs.

## Prerequisites

- Go 1.27.3 or a compatible toolchain
- CGO support and a C compiler for SQLite
- Docker and Docker Compose for the containerized setup

## Architecture

The application follows a layered structure:

- `handler/`: Echo HTTP handlers and error handling
- `service/`: tenant application logic
- `repository/`: repository interfaces and SQLite implementation
- `models/`: domain models
- `telemetry/`: OpenTelemetry setup
- `prometheus/`: Prometheus scrape configuration
- `loadtests/`: k6 tenant load test

The main process connects to `database/repository.db`, initializes the SQLite schema, registers the tenant and metrics routes, and starts an HTTP server on `PORT` (default `8080`).

## Run

### Docker Compose

From the repository root:

```sh
docker compose up --build
```

This starts the API on port `8080`, Prometheus on `9090`, and Grafana on `3001` by default. Override the API host port with `ACCESS_MANAGEMENT_PORT`:

```sh
ACCESS_MANAGEMENT_PORT=8081 docker compose up --build
```

Compose stores the SQLite database and application logs in named volumes.

### Locally

Create the runtime directories if needed, then run:

```sh
mkdir -p database logs
PORT=8080 go run .
```

The API is then available at `http://localhost:8080`.

## Testing

Run the Go test suite locally:

```sh
go test ./...
```

Run the suite in the Compose test container:

```sh
docker compose run --rm tests
```

## Load tests

The k6 tenant test is in `loadtests/tenants.js`. It runs 5 virtual users for 30 seconds and exercises create, fetch-by-ID, fetch-by-name, update, list, and delete operations. Checks validate statuses and selected response fields/messages; the script does not define performance thresholds.

Start the application and k6 in a separate Compose project to isolate the load-test database and logs:

```sh
docker compose -p access-management-loadtest --profile testing up -d access-management
docker compose -p access-management-loadtest --profile testing run --rm k6 run /scripts/tenants.js
```

The k6 container sends requests to `http://access-management:8080/tenants` over the Compose network. If port 8080 is already in use on the host, override the load-test host port:

```sh
ACCESS_MANAGEMENT_PORT=8081 docker compose -p access-management-loadtest --profile testing up -d access-management
```

The host port is for access from your machine; k6 still connects to port 8080 inside Compose.

Stop and remove the load-test containers and network:

```sh
docker compose -p access-management-loadtest down
```

To remove the load-test project's database and log volumes too:

```sh
docker compose -p access-management-loadtest down -v
```
