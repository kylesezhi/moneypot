# Moneypot

A single-user, self-hosted budget tracker. Each budget is a plain-text file in a
data directory, served by a small Go binary with an embedded Svelte app. There is
no database, account system, or cloud dependency.

## Requirements

- [mise](https://mise.jdx.dev/) to install the pinned Go 1.23 and Node 22
  toolchains and run every task.
- Docker with Compose v2 for the container workflow (optional for local
  development).

## Quick start

```sh
mise trust
mise run setup
mise run build
mise run serve
```

Open <http://127.0.0.1:8002>. `mise run serve` reads and writes `./data`.

For the container workflow:

```sh
mkdir -p data
chown 1000:1000 data
mise run docker:up
```

Open <http://localhost:8002>. The container runs as UID/GID `1000:1000`, so the
bind-mounted `data/` directory must be writable by that user.

## Development loop

Run the API and the Vite dev server in two terminals:

```sh
# terminal 1 — Go API and file store on :8002
mise run serve

# terminal 2 — Vite on :5173, proxying /api and /healthz to :8002
mise run dev
```

Open <http://127.0.0.1:5173>. Edit Svelte/TypeScript/CSS files and the browser
hot-reloads; the Go server picks up API changes when restarted.

## Tasks

`mise.toml` is the source of truth. Run `mise tasks` to list the current set.

| Task | Description |
|---|---|
| `mise run setup` | Install pinned toolchains, frontend dependencies, and Go modules |
| `mise run dev` | Vite dev server on `:5173`, proxying `/api` and `/healthz` to `:8002` |
| `mise run serve` | Run the Go server against `./data` |
| `mise run build` | Build `web/dist`, then the static binary at `bin/moneypot` |
| `mise run web:build` | Build the SPA into `web/dist` |
| `mise run test` | Run Go tests, `svelte-check`, and Vitest |
| `mise run lint` | Run `go vet` and the frontend linter |
| `mise run fmt` | Format Go and frontend sources |
| `mise run docker:build` | Build the production image as `moneypot` |
| `mise run docker:up` | Build and start the container with Compose |
| `mise run clean` | Remove `bin/` and `web/dist/` build output |

## CI and local parity

Run the same sequence locally that CI runs:

```sh
mise run setup && mise run test && mise run build
```

`mise run test` covers the Go unit/store/API tests, TypeScript and Svelte
diagnostics, and the Vitest suite. `mise run build` proves the production SPA
and binary still compile together.
