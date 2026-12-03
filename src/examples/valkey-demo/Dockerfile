# Build stage
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/valkey-demo

# Runtime stage: scratch for minimal attack surface.
# redis/go-redis/v9 is pure Go, so CGO_ENABLED=0 works. If this were switched
# to valkey-io/valkey-glide, we would need CGO_ENABLED=1 and a glibc base
# image such as gcr.io/distroless/base instead.
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/server"]
