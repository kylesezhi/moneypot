# syntax=docker/dockerfile:1

# Frontend build: install locked dependencies and compile the Svelte SPA.
FROM node:22-alpine AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Go build: compile a static server with the SPA embedded. The frontend stage
# supplies web/dist; only the Go source needed for the binary is copied.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/embed.go ./web/embed.go
COPY --from=web /src/dist ./web/dist
RUN mkdir -p /out/data && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/moneypot ./cmd/moneypot

# Runtime: a scratch image containing only the binary. No shell or curl, so
# health checks use the built-in `moneypot healthcheck` subcommand. The image
# intentionally declares no VOLUME: data is bind-mounted from the host directory
# /home/kyle/moneypot/data so backups are a plain directory copy.
FROM scratch
COPY --from=build /out/moneypot /moneypot
COPY --from=build --chown=1000:1000 /out/data /data

USER 1000:1000
ENV DATA_DIR=/data \
    LISTEN_ADDR=0.0.0.0:8002
EXPOSE 8002

ENTRYPOINT ["/moneypot"]
