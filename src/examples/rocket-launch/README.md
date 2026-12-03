# Rocket Launch (Go)

A simple demo application for Entur's platform, written in Go following
[Entur platform standards](https://github.com/entur/ai/blob/main/AGENTS.md).

Combines the main HTTP application with GCP Cloud Profiler integration.

## Requirements

- Go 1.25+
- Docker (optional)

## Running locally

```bash
export BUCKET_NAME=your-bucket-name
export GCP_PROJECT=your-gcp-project
go run ./cmd/rocket-launch
```

The server starts on port 8080 by default. Override with `PORT` environment variable.

## Endpoints

| Endpoint          | Description                                      |
|-------------------|--------------------------------------------------|
| `GET /`           | Returns content of `rocket.txt` from GCS bucket  |
| `GET /headers`    | Echoes back request headers                      |
| `GET /actuator/health/liveness`  | Kubernetes liveness probe         |
| `GET /actuator/health/readiness` | Kubernetes readiness probe        |
| `GET /top-secret`    | Fetches `ROCKET_SECRET` from GCP Secret Manager |
| `GET /rocket-secret` | Returns `ROCKET_SECRET` from environment variable |
| `GET /fail-secret`   | Intentionally fails (500 error)               |
| `GET /actuator/prometheus` | Prometheus metrics                       |

## Cloud Profiler

When `GCP_PROJECT` is set, the application automatically starts the Google Cloud
Profiler agent. This enables continuous CPU and memory profiling in GCP environments.
If the profiler fails to start, the application continues running without profiling.

## Testing

```bash
go test ./...
```

## Docker

```bash
docker build -t rocket-launch .
docker run -p 8080:8080 rocket-launch
```

## Environment variables

| Variable       | Required | Description                                |
|----------------|----------|--------------------------------------------|
| `PORT`         | No       | Server port (default: `8080`)              |
| `BUCKET_NAME`  | No       | GCS bucket containing `rocket.txt`         |
| `GCP_PROJECT`  | No       | GCP project ID for Secret Manager and Cloud Profiler |
| `ROCKET_SECRET`| No       | Secret value for `/rocket-secret` endpoint |
