# Valkey Demo (Go)

Reference application for connecting a Go service on GKE to [Memorystore for Valkey](https://cloud.google.com/memorystore/docs/valkey) using the Google-recommended client library `github.com/redis/go-redis/v9` with IAM authentication.

Follows [Entur platform standards](https://github.com/entur/ai/blob/main/AGENTS.md).

## Client library

Google's Memorystore for Valkey documentation recommends `redis/go-redis` v9.11.0 or later. The client authenticates via `CredentialsProvider`, which returns an OAuth2 access token as the password on every reconnect, so tokens refresh automatically.

`redis/go-redis` is pure Go and builds with `CGO_ENABLED=0`, which is why the runtime image is `scratch`. `valkey-io/valkey-glide/go/v2` requires CGO (Rust core) and does not build on Alpine musl or run on scratch.

## Running locally

Without a Valkey instance the app still starts. `/actuator/health/liveness` returns 200, `/valkey/ping` and `/actuator/health/readiness` return 503:

```bash
go run ./cmd/valkey-demo/main.go
```

With a reachable Valkey instance:

```bash
export VALKEY_HOST=10.0.0.5
export VALKEY_PORT=6379
export CA="$(cat ca.pem)"                          # PEM contents
export VALKEY_IAM_SERVICE_ACCOUNT=svc@proj.iam.gserviceaccount.com  # optional
go run ./cmd/valkey-demo/main.go
```

## Endpoints

| Endpoint                          | Description                                    |
|-----------------------------------|------------------------------------------------|
| `GET /valkey/ping`                | Round-trip PING against Valkey                 |
| `GET /actuator/health/liveness`   | Kubernetes liveness probe (never checks deps)  |
| `GET /actuator/health/readiness`  | 200 when Valkey PING succeeds, 503 otherwise   |
| `GET /actuator/prometheus`        | Prometheus metrics                             |

## Environment variables

| Variable                     | Required | Description                                                              |
|------------------------------|----------|--------------------------------------------------------------------------|
| `PORT`                       | No       | Server port (default: `8080`)                                            |
| `GCP_PROJECT`                | No       | GCP project ID (enables Cloud Profiler when set)                         |
| `VALKEY_HOST`                | No       | Memorystore for Valkey endpoint host                                     |
| `VALKEY_PORT`                | No       | Valkey port (default: `6379`)                                            |
| `CA`                         | No       | PEM-encoded CA certificate for the Valkey TLS endpoint                   |
| `VALKEY_IAM_SERVICE_ACCOUNT` | No       | Service account to impersonate; falls back to workload identity if empty |

## Testing

```bash
go test ./...
```

## Docker

```bash
docker build -t valkey-demo .
docker run -p 8080:8080 valkey-demo
```
