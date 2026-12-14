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
# data is stored on the host at /home/kyle/moneypot/data
mise run docker:up
```

`mise run docker:up` runs `mise run docker:data` first, which creates
`/home/kyle/moneypot/data` and owns it for the container's UID/GID `1000:1000`.
Open <http://localhost:8002>. If you prefer to drive Compose directly, create the
directory yourself first:

```sh
mkdir -p /home/kyle/moneypot/data
chown 1000:1000 /home/kyle/moneypot/data
docker compose up -d --build
```

The container does not declare a Docker volume. Its `/data` directory is always
the host path above, bind-mounted into the container, so backups are a normal
directory copy.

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
| `mise run docker:data` | Create the host data directory `/home/kyle/moneypot/data` for Compose |
| `mise run docker:build` | Build the production image as `moneypot` |
| `mise run docker:up` | Create the data directory and start the container with Compose |
| `mise run docker:prune` | Remove unused Docker build cache on this host (affects all projects) |
| `mise run clean` | Remove `bin/` and `web/dist/` build output, keeping the embed placeholder |

## CI and local parity

Run the same sequence locally that CI runs:

```sh
mise run setup && mise run test && mise run build
```

`mise run test` covers the Go unit/store/API tests, TypeScript and Svelte
diagnostics, and the Vitest suite. `mise run build` proves the production SPA
and binary still compile together.

## Data directory

Budgets live in `DATA_DIR`:

| Context | Default |
|---|---|
| Binary | `./data` |
| `mise run serve` | `./data` |
| Container host location | `/home/kyle/moneypot/data` |
| Container mount point | `/data` |

The directory is created at startup if it does not exist. For the container,
`mise run docker:data` (also run by `mise run docker:up`) creates and owns the
host directory. It contains one `<name>.txt` file per active budget plus an
`archive/` directory once a budget has been archived. Files are re-read on every
request, so hand edits are visible on the next page load; there is no file
watcher or cache. Individual budget files are capped at 1 MiB.

### File format

```text
max: 1250.00
currency: USD

2026-12-09  -145.00  Linen rentals
2026-12-10  -210.00  Bakery cake
2026-12-11  -390.00  Wine case
2026-12-12  -250.00  Live jazz trio
2026-12-12  -340.00  Florist deposit
```

- Files are UTF-8. LF is written; CRLF is accepted on read, and a leading UTF-8
  BOM is stripped.
- Blank lines and lines starting with `#` are ignored. Comments are **not**
  preserved when the app rewrites a file.
- Header lines are `key: value` with lowercase keys. `max` (a decimal greater
  than zero) and `currency` (`USD` or `CLP`) are required. Duplicate or unknown
  header keys are warnings.
- Entry lines are `<YYYY-MM-DD>  <amount>  <note>`, separated by whitespace. The
  date must be a real calendar date. The amount has an optional sign, must be
  non-zero, and may use at most the currency's precision (USD 2 decimals, CLP
  0). Positive amounts are refunds/credits; negative amounts are spending. The
  note is optional, trimmed, and limited to 500 characters.
- On every successful save the server rewrites the file canonically: `max`,
  `currency`, a blank line, then entries sorted by date ascending (equal dates
  keep their relative order), with two spaces between fields and LF line
  endings.

To hand-create a budget, write a valid file and reload the app:

```sh
cat > data/Groceries.txt <<'TXT'
max: 1250.00
currency: USD

2026-12-09  -145.00  Linen rentals
2026-12-12  -340.00  Florist deposit
TXT
```

For the container, write the file at `/home/kyle/moneypot/data/Groceries.txt`
instead; that directory is the bind-mounted `/data` inside the container.

### Malformed files and warnings

Malformed entry lines are skipped and reported as warnings with line numbers;
unknown, duplicate, missing, or invalid headers are also reported. A budget with
any warning is **read-only**: the UI shows what needs attention and disables
adding, editing, and deleting entries, but renaming and archiving remain
available. Fix the file by hand and reload the page to restore editing. Writes
are blocked while warnings exist so malformed data is never silently dropped.

### Concurrent hand edits

Every load carries a content-hash `ETag`; every save sends that hash back. If a
budget file changed after the screen loaded it, the server rejects the save with
`409 stale` and leaves the file untouched. The app shows a “file changed” toast
and reloads the latest version instead of overwriting the hand edit. Reapply your
change against the reloaded data.

### Archive

Archiving a budget moves its file to `data/archive/<name>.txt` instead of
deleting it. Archived budgets disappear from the app. If the destination name
already exists, the server appends `-2`, `-3`, and so on. To restore one, move
it back into `data/` (for example
`mv data/archive/Groceries.txt data/`) and reload the app. For the container,
use `/home/kyle/moneypot/data/` in place of `data/`.

## Backup and restore

Budget files are the entire database, so a directory copy is a complete backup.
Stop writes first for a consistent snapshot:

```sh
# local binary: stop the server, or just copy while it is idle
cp -a data "data-backup-$(date +%F)"

# Compose: data lives on the host, outside Docker's storage
docker compose stop
cp -a /home/kyle/moneypot/data "/home/kyle/moneypot/data-backup-$(date +%F)"
docker compose start
```

Writes use a temp file, fsync, and atomic rename, so a copy taken while the app
is running is usually safe, but stopping the server removes any doubt. The
backup includes active budgets, `archive/`, and any hand-edited files.

To restore, replace the whole directory while the server is stopped:

```sh
docker compose down
mv /home/kyle/moneypot/data /home/kyle/moneypot/data.broken
cp -a /home/kyle/moneypot/data-backup-2026-12-12 /home/kyle/moneypot/data
docker compose up -d
```

For the local binary, do the same with `./data` while `mise run serve` is
stopped.

## Exposure and security

Moneypot has **no authentication**: anyone who can reach the port can read and
modify every budget. It also serves plain HTTP; it does not terminate TLS.

- The binary defaults to `LISTEN_ADDR=0.0.0.0:8002`, which is reachable from the
  LAN. The `mise` development tasks set `LISTEN_ADDR=127.0.0.1:8002`; the
  container image sets `0.0.0.0:8002` so Docker can publish the port.
- On startup the server logs a warning when it binds a non-loopback address.
- For local-only use, set `LISTEN_ADDR=127.0.0.1:8002`.
- For remote use, put Moneypot behind a VPN or an authenticating HTTPS reverse
  proxy. Do not expose it directly to the internet.
- Keep the data directory readable only by the user running the server. The
  container runs as UID/GID `1000:1000`, so `/home/kyle/moneypot/data` must be
  owned by that user (`mise run docker:data` does this).

## PWA and offline behavior

The app ships a web app manifest (name, standalone display, theme color,
192/512 and maskable icons) and can be installed to a phone or desktop home
screen. It deliberately has **no service worker and no offline cache**:
Moneypot is online-only and needs the server for every read and write. Deep
links such as `/b/Groceries` are served by the Go binary's SPA fallback.
