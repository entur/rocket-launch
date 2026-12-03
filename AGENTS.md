# Project-specific instructions

See <https://github.com/entur/ai> for Entur-wide standards.

## Project overview

**rocket-launch** is a test/reference application owned by **Team Plattform** at Entur.
This repository holds the application code. It is built and tested here; deployment is
handled elsewhere.

## Repository layout

```text
rocket-launch/
  .github/workflows/               # PR checks, image build, dispatch trigger
  src/examples/
    rocket-launch/                 # Go implementation (stdlib net/http + Cloud Profiler)
    valkey-demo/                   # Valkey demo
```

## Application

The application exposes these HTTP endpoints on port **8080**:

| Endpoint             | Description                                    |
|----------------------|------------------------------------------------|
| `GET /`              | Returns content of `rocket.txt` from GCS bucket |
| `GET /headers`       | Echoes request headers                          |
| `GET /actuator/health/liveness`  | Kubernetes liveness probe           |
| `GET /actuator/health/readiness` | Kubernetes readiness probe          |
| `GET /top-secret`    | Fetches `ROCKET_SECRET` from GCP Secret Manager |
| `GET /rocket-secret` | Returns `ROCKET_SECRET` from environment variable |
| `GET /fail-secret`   | Intentionally returns 500 (testing)             |
| `GET /actuator/prometheus` | Prometheus metrics                        |

## Key environment variables

| Variable         | Description                          |
|------------------|--------------------------------------|
| `BUCKET_NAME`    | GCS bucket name for `/` endpoint     |
| `ROCKET_SECRET`  | Secret value for secret endpoints    |
| `GCP_PROJECT`    | GCP project ID for Secret Manager    |
| `PORT`           | Default `8080`, HTTP server port     |

## Implementation

### Go (`src/examples/rocket-launch/`)

- **Go 1.25+**, stdlib `net/http` with Go 1.22+ method-aware routing
- **Profiling:** `cloud.google.com/go/profiler` (GCP Cloud Profiler, enabled when `GCP_PROJECT` is set)
- **Logging:** `github.com/entur/go-logging` (structured JSON for GCP)
- **Metrics:** `github.com/prometheus/client_golang`
- **Dockerfile:** multi-stage, `scratch`
- Run locally: `go run ./cmd/rocket-launch`
- Test: `go test ./...`

## Overrides and additions

### Security

- Never hardcode secrets.
- All containers run as non-root (`scratch` base image).
- HTTP responses must include `X-Content-Type-Options: nosniff` and
  `Strict-Transport-Security: max-age=15724800; includeSubdomains`.
- Error responses must not leak internal details (stack traces, database errors).
- CRC32C verification is required when reading secrets from Secret Manager.

### Conventions

- Conventional commits: `feat`, `fix`, `docs`, `refactor`, `ci`, etc.
- The application must start even when dependencies are unavailable (GCS, Secret
  Manager). Endpoints should return error messages, not crash.
