# -------- Build stage --------
FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/sen ./cmd/sen

# -------- Runtime stage --------
FROM alpine:3.20
WORKDIR /
COPY --from=build /out/sen /sen

# Run as non-root for security.
USER 65532:65532

# Defaults (override via env)
ENV INTERVAL=10m TIMEOUT=5s WARN_DAYS=14 CRITICAL_DAYS=7 PANIC_DAYS=3 DEDUP_HOURS=24

ENTRYPOINT ["/sen"]
