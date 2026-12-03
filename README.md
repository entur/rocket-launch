# Rocket Launch

![rocket-launch](rocket-launch.jpg)

> Reference application used by Team Plattform to experiment with and verify the Entur platform

## Overview

Rocket Launch is a sandbox application used by **Team Plattform** at Entur for testing platform features. It is not a production service -- it exists to help the platform team try out and validate new capabilities.

This repository contains the application code. It is built and tested here with GitHub Actions; deployment is handled in a separate private repository, triggered through the OSS Dispatcher.

---

## HTTP Endpoints

The application exposes these HTTP endpoints on port **8080**:

| Endpoint                         | Description                                       |
| -------------------------------- | ------------------------------------------------- |
| `GET /`                          | Returns content of `rocket.txt` from a GCS bucket |
| `GET /headers`                   | Echoes request headers                            |
| `GET /actuator/health/liveness`  | Kubernetes liveness probe                         |
| `GET /actuator/health/readiness` | Kubernetes readiness probe                        |
| `GET /top-secret`                | Fetches `ROCKET_SECRET` from GCP Secret Manager   |
| `GET /rocket-secret`             | Returns `ROCKET_SECRET` from environment variable |
| `GET /fail-secret`               | Intentionally returns 500 (testing)               |
| `GET /actuator/prometheus`       | Prometheus metrics                                |

---

## Development

- **Go 1.25+**, stdlib `net/http` with Go 1.22+ method-aware routing
- **Profiling:** `cloud.google.com/go/profiler` (GCP Cloud Profiler)
- **Logging:** `github.com/entur/go-logging` (structured JSON for GCP)
- **Metrics:** `github.com/prometheus/client_golang`
- **Container:** multi-stage build, `gcr.io/distroless/static-debian12:nonroot`

```bash
cd src/examples/rocket-launch

# Run locally
go run ./cmd/rocket-launch

# Run tests
go test ./...
```

### Key environment variables

| Variable        | Description                         |
| --------------- | ----------------------------------- |
| `BUCKET_NAME`   | GCS bucket name for the `/` endpoint |
| `ROCKET_SECRET` | Secret value for secret endpoints   |
| `GCP_PROJECT`   | GCP project ID for Secret Manager   |
| `PORT`          | HTTP server port, default `8080`    |

---

## CI

On pull requests: Go tests, Dockerfile lint, Docker image build and image scan. The built images are handed over to the private deployment repository through the OSS Dispatcher.

---

## License

[EUPL v1.2](LICENCE.md) © Entur AS
