# Moneypot — Implementation Plan

A single-user, self-hosted budget tracker. The database is a directory of plain-text
files: **one file per budget**, each holding the budget's limit, currency, and ledger.
The UI is a mobile-first Svelte SPA embedded in a tiny Go binary/Docker image.

Reference prototypes live in `reference/` (`all_budgets.html`, `budget_tracker.html`,
`budget_setup.html`). They are the source of truth for layout, tokens, copy, and
behavior; they currently persist to `localStorage` and are replaced by the file store.

---

## 1. Product decisions (locked)

| Decision | Choice |
|---|---|
| Unit of storage | One `.txt` file per budget |
| Budget identity | Filename is the name (`Groceries.txt`), case-insensitive uniqueness |
| Budget fields | `max` (lifetime limit, static, soft) + `currency` (USD or CLP, fixed) |
| Limit semantics | Draw down a fixed max over the lifetime; no monthly reset |
| Entries | Dated, signed amounts (`-` = spend, `+` = refund/credit) |
| UI entry | Expense-only form; credits only via hand-editing the file |
| Edit/delete entries | Position/index-based; tap row to edit, `×` to delete with confirm |
| Write strategy | Full canonical rewrite on every save |
| File order | Entries sorted by date ascending; equal dates keep relative order |
| Malformed lines | Skip + warn; **writes are blocked until the file parses cleanly** |
| Bad data on save | Never silently dropped (because writes are blocked while warnings exist) |
| Budget CRUD | Create, rename, edit max, archive (not hard delete) |
| Currency on edit | Locked after creation; max remains editable |
| Home ordering | File mtime, newest first |
| Currency scope | USD and CLP only; other codes are a warning |
| Product name | **Moneypot** |
| Users/auth | Single user, self-hosted, no auth |
| Reachability | Bind `0.0.0.0` by default (LAN/phone), with an explicit exposure warning |
| Offline | Installable PWA manifest, online-only (no service worker) |
| Backend | Go, standard library only |
| Toolchain | mise pins Go + Node; every script (setup → run → test → docker) is a `mise run` task |
| Frontend | Svelte + TypeScript + Vite, Tailwind built at compile time |
| Assets | Self-hosted WOFF2 font subsets; inline SVG icons (no CDNs) |
| API | JSON REST under `/api/*` |
| Runtime | `DATA_DIR` (default `./data`), `LISTEN_ADDR` (default `0.0.0.0:8002`) |
| Container | Multi-stage build → `scratch`, non-root, ~10–15 MB; data bind-mounted from the host |

---

## 2. Screens (ported from `reference/`)

### All Budgets (`/`)
- Header: “Budgets”, “N active budgets”, primary “New budget” button.
- Cards sorted by file mtime descending, each showing:
  name, `% used`, remaining (or negative remaining when over), “spent of max”,
  item count, and the over-budget banner (“Exceeding by …”).
- USD formatting `$1,335.00`; CLP formatting `CLP $408.000` (dot grouping, 0 decimals).
- Over-budget cards use `error` color/banner exactly as the reference.
- Empty state: “No budgets yet” + New budget CTA.
- Cards with warnings show a small “needs attention” badge.

### Budget Tracker (`/b/:name`)
- Header: budget name + “Edit limit” (→ setup edit).
- Hero meter: remaining or negative amount, `% used`, “spent of max”.
- Over-budget alert banner with “Exceeding by …”.
- “Record expense” card: Description (required), Date (defaults to today),
  Cost (positive, `> 0`, `inputmode=decimal`), Add expense button.
- Expenses list: newest first (date desc, newest-appended first on ties), each row
  shows note, date (`Dec 12, 2026`), amount, and a `×` delete button.
- Tap a row → prefilled edit modal (note/date/amount) with Save/Cancel.
- `×` → confirmation modal before deleting.
- Warning banner (and disabled add/edit/delete controls) when the file has parse
  warnings or an invalid header.

### Budget Setup (`/new` and `/b/:name/edit`)
- Create: Name, Currency toggle (USD / CLP), Limit, “Soft limit tracking” info note,
  Save budget → creates the file and opens the tracker.
- Edit: same form, preloaded; currency shown read-only; Save updates max and/or renames
  the file; danger zone “Archive budget” with confirmation.
- Validation: unique name (case-insensitive), limit > 0, name length/charset rules.

### PWA
- `manifest.webmanifest` (name Moneypot, `display: standalone`, `start_url: "/"`),
  theme color, 192/512 + maskable + apple-touch icons.
- No service worker; the app requires the server.

---

## 3. File format

Canonical example (`data/Groceries.txt`):

```text
max: 1250.00
currency: USD

2026-12-09  -145.00  Linen rentals
2026-12-10  -210.00  Bakery cake
2026-12-11  -390.00  Wine case
2026-12-12  -250.00  Live jazz trio
2026-12-12  -340.00  Florist deposit
```

### Grammar
- UTF-8; LF on write; CRLF accepted on read; UTF-8 BOM stripped.
- Blank lines ignored. Lines beginning with `#` are comments (accepted on read,
  **not preserved** by the canonical rewrite).
- Header: `key: value`, keys lowercase.
  - `max` — required, decimal `> 0`, precision ≤ currency exponent.
  - `currency` — required, `USD` or `CLP`.
  - Unknown header keys are a warning (blocks writes).
- Entry line: `<YYYY-MM-DD><whitespace><amount><whitespace><note?>`
  - Date must be a valid calendar date.
  - Amount: optional sign, digits, optional fraction; must be non-zero; precision
    must not exceed the currency exponent (USD 2, CLP 0). Fewer decimals are accepted
    and canonicalized on write.
  - Note: rest of the line, trimmed; may be empty; max 500 runes; may contain spaces.
- Missing/invalid `max` or `currency` = header error (budget is read-only; UI shows the
  problem and allows rename/archive but not content edits).
- Any skipped line or unknown header key = warning → content writes blocked until the
  file is fixed by hand.

### Canonical rewrite
On any successful content save the server re-renders:
`max`, `currency`, blank line, then all entries sorted by date ascending (stable).
This drops comments and any reformatting. Writes are only permitted when the parse is
clean, so nothing is lost silently.

### Filesystem rules
- Data dir contains `*.txt` files plus an `archive/` directory.
- Listing uses immediate children only; ignores dotfiles, `archive/`, non-`.txt` files,
  and directories.
- Name = basename minus `.txt`. Validation: 1–100 chars, no `/`, `\`, NUL, control
  chars; not `.`/`..`; must not start with `.`; trimmed; unique case-insensitively.
- Rename is an atomic file move; `.txt` is added automatically if typed.
- Archive moves the file to `archive/<name>.txt`, with `-2`, `-3`, … on collision.
  Archived budgets do not appear in the app.
- Writes: temp file in the same directory → fsync → rename over target; fsync the
  directory best-effort. A store mutex serializes writes.
- No caching/watching: every request re-reads the file, so hand edits are picked up.

---

## 4. Money and totals

- Store money as **int64 minor units**; never use floats.
- Currency exponents: `USD = 2`, `CLP = 0`.
- Parse decimal strings exactly (string split / integer math).
- `spent = -sum(amounts)` (expenses are negative; credits positive).
- `remaining = max - spent` (may exceed max after net credits).
- `percentUsed = max(0, round(spent / max * 100))`; can exceed 100 when over.
- `overBudget = spent > max`.
- Display (frontend mirrors backend):
  - USD: `$1,250.00` (en-US grouping, 2 decimals).
  - CLP: `CLP $600.000` (es-CL grouping, 0 decimals).
  - Negative: leading `-` before the whole formatted value (`-$85.00`, `-CLP $11.200`).
- Dates are opaque ISO `YYYY-MM-DD` strings; the browser supplies “today”; the server
  does no timezone math.

---

## 5. HTTP API

All money fields are **minor-unit integers**. Errors: `{ "error": { "code", "message", "details"? } }`.

| Method & path | Purpose |
|---|---|
| `GET /healthz` | Liveness (also used by the container healthcheck subcommand) |
| `GET /api/budgets` | List summaries, mtime desc |
| `POST /api/budgets` | Create `{name, max, currency}` → 201 |
| `GET /api/budgets/{name}` | Full budget + entries + warnings + `etag` |
| `PATCH /api/budgets/{name}` | `{newName?, max?}`; currency rejected; rename allowed |
| `DELETE /api/budgets/{name}` | Archive (move to `archive/`) → 204 |
| `POST /api/budgets/{name}/entries` | Add `{date, amount, note}` |
| `PATCH /api/budgets/{name}/entries/{index}` | Edit `{date?, amount?, note?}` |
| `DELETE /api/budgets/{name}/entries/{index}` | Delete by file-order index → 204 |

Budget summary/detail shape:

```json
{
  "name": "Groceries",
  "max": 125000,
  "currency": "USD",
  "currencyExponent": 2,
  "spent": 108500,
  "remaining": 16500,
  "percentUsed": 87,
  "entryCount": 5,
  "overBudget": false,
  "updatedAt": "2026-12-12T18:04:11Z",
  "readOnly": false,
  "etag": "sha256:…",
  "entries": [
    { "index": 0, "date": "2026-12-09", "amount": -14500, "note": "Linen rentals" }
  ],
  "warnings": [{ "line": 7, "message": "invalid date" }]
}
```

### Concurrency and safety
- `GET` returns a content-hash `etag`. Mutations send `If-Match`; mismatch → 409
  `stale` so the UI can reload instead of clobbering a hand edit.
- Entry `index` is the position in the file (date-sorted ascending). The UI displays
  newest first but uses the returned index for mutations.
- Content mutations return 409 `read_only` when the file has warnings/errors.
- Rename and archive remain allowed for read-only budgets (they don't rewrite content).

### Server behavior
- Go 1.23 `net/http` routing (`GET /api/budgets/{name}`), `log/slog`, graceful shutdown.
- Middleware: request logging, security headers (nosniff, referrer policy, CSP),
  64 KB body limit, panic recovery.
- Embeds `web/dist`; serves hashed assets with long cache and `index.html` for
  non-API routes (SPA deep links). `index.html` is `no-cache`.
- Prints a clear warning when listening on a non-loopback address without auth.
- Startup creates `DATA_DIR` if missing.

---

## 6. Frontend

- Svelte 5 + TypeScript + Vite; Tailwind 3.4 built at compile time with the reference
  palette, radii, spacing, fonts, and type scale ported into `tailwind.config`.
- Self-hosted WOFF2 subsets: Plus Jakarta Sans (600/700), Instrument Sans
  (400/500/600), Spline Sans Mono (500/600). Inline SVG icons: add, close, tune,
  arrow_back, info, archive/delete. No Google Fonts, no Material Symbols, no CDN.
- Minimal history-API router (no heavy dependency):
  `/`, `/new`, `/b/:name`, `/b/:name/edit`, plus a not-found view.
- `lib/api.ts`: typed client, `encodeURIComponent` for names, sends `If-Match`,
  surfaces 409 `stale` by reloading.
- `lib/money.ts`: exact decimal-string → minor units, minor units → display string,
  mirrored by unit tests.
- Components: top bar, buttons, cards, progress meter, budget card, expense row,
  modal (focus trap + Escape), banner/toast, currency toggle, form fields.
- Mobile details: `max-w-md`, safe-area insets, 44px tap targets, `inputmode=decimal`,
  native date input, focus rings, aria labels as in the reference.
- Vite dev server on `:5173` proxies `/api` and `/healthz` to `127.0.0.1:8002`
  (see `mise run dev`), so the SPA hot-reloads without rebuilding the Go binary.
- State: per-screen fetch on mount; sessionless; tiny toast store for errors.
- `svelte-check` in CI/local; Vitest for money and API-name encoding.

---

## 7. Repository layout

```text
moneypot/
  cmd/moneypot/main.go          # config, store, server, healthcheck subcommand
  internal/budget/              # types, money, parse, render, validate, totals
    budget.go money.go parse.go render.go *_test.go
  internal/store/               # list/load/save/create/rename/archive, atomic writes, etag
    store.go store_test.go
  internal/api/                 # handlers, middleware, embedded SPA fallback
    server.go handlers.go server_test.go
  web/                          # Svelte + Vite app (dist/ embedded)
    package.json vite.config.ts tailwind.config.js
    src/{main.ts,App.svelte,lib,routes,components}
    public/{manifest.webmanifest,icons}
  reference/                    # original prototypes (kept)
  mise.toml                     # pinned Go/Node + all dev/build/test/run tasks
  Dockerfile
  compose.yaml
  README.md
  PLAN.md
```

---

## 8. Tooling, Docker, and operations

### Toolchain (mise)

`mise.toml` is the single entry point for versions and scripts — there is **no
Makefile**. After cloning: `mise trust && mise run setup`.

```toml
[tools]
go = "1.23"
node = "22"

[env]
DATA_DIR = "./data"
LISTEN_ADDR = "127.0.0.1:8002"

[tasks.setup]
description = "Install pinned toolchains and all dependencies"
run = ["mise install", "npm --prefix web ci", "go mod download"]

[tasks.dev]
description = "Vite dev server on :5173, proxying /api to :8002"
run = "npm --prefix web run dev"

[tasks.serve]
description = "Run the Go server against ./data"
run = "go run ./cmd/moneypot"

[tasks.build]
description = "Build web/dist, then the static binary"
depends = ["web:build"]
run = "go build -trimpath -ldflags='-s -w' -o bin/moneypot ./cmd/moneypot"

[tasks."web:build"]
description = "Build the SPA into web/dist"
run = "npm --prefix web run build"

[tasks.test]
description = "Go tests, svelte-check, and Vitest"
run = ["go test ./...", "npm --prefix web run check", "npm --prefix web run test"]

[tasks.lint]
run = ["go vet ./...", "npm --prefix web run lint"]

[tasks.fmt]
run = ["gofmt -l -w .", "npm --prefix web run format"]

[tasks."docker:data"]
description = "Create the host data directory used by the container"
run = "mkdir -p /home/kyle/moneypot/data && chown 1000:1000 /home/kyle/moneypot/data"

[tasks."docker:build"]
run = "docker build -t moneypot ."

[tasks."docker:up"]
depends = ["docker:data"]
run = "docker compose up -d --build"

[tasks.clean]
run = "rm -rf bin web/dist && mkdir -p web/dist && touch web/dist/.gitkeep"
```

- **Dev loop** = two terminals: `mise run serve` (Go API on `:8002`) and
  `mise run dev` (Vite on `:5173` with `server.proxy` forwarding `/api` and
  `/healthz` to `127.0.0.1:8002`). Embedded `web/dist` is only needed for
  `mise run build` / Docker.
- **CI/local parity**: `mise run setup && mise run test && mise run build`.
- Docker stages keep their own `golang:1.23-alpine` / `node:22-alpine` images;
  the versions mirror `mise.toml` but the container build never runs mise.
- `mise.toml` replaces the Makefile; tasks are the documented commands in
  `README.md`, so contributors never need to know raw `go`/`npm` invocations.

### Docker

Multi-stage build:

1. `node:22-alpine` — `npm ci && npm run build` → `web/dist`.
2. `golang:1.23-alpine` — copy `web/dist`, `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`.
3. `scratch` — binary only, `USER 1000:1000`, `ENV DATA_DIR=/data LISTEN_ADDR=0.0.0.0:8002`,
   `EXPOSE 8002`. The image declares **no** `VOLUME`; `/data` is supplied by a
   host bind mount so Docker never creates an anonymous data volume.

- Expected image ~10–15 MB, minimal RAM.
- Binary supports `moneypot healthcheck` hitting `127.0.0.1:8002/healthz`, so compose can
  healthcheck without a shell in the image.
- Container data is hard-coded on the host at `/home/kyle/moneypot/data` and
  bind-mounted to `/data`. Backups are therefore a plain directory copy and the data
  survives container rebuilds/recreates. `mise run docker:data` creates the directory,
  owns it for UID/GID `1000:1000`, and runs automatically as a dependency of
  `mise run docker:up`.
- `compose.yaml`: `ports: "8002:8002"`, `volumes: /home/kyle/moneypot/data:/data`,
  `restart: unless-stopped`.
- Document the host data path and the directory-creation task in `README.md`; direct
  `docker compose up` users must create and chown `/home/kyle/moneypot/data` first.
- `.dockerignore`: `.git`, `node_modules`, `web/dist`, `data`.
- `README.md`: `mise trust && mise run setup` bootstrap, dev/build/test/docker task
  table, format spec, backup (`cp -a /home/kyle/moneypot/data …` for the container),
  and the no-auth exposure warning.

---

## 9. Testing

- **Go unit**: parser/renderer table tests (comments, CRLF, malformed lines, precision,
  bad headers, invalid dates), money conversion, name validation.
- **Go store**: create/load/save/rename/archive, collisions, atomic writes, etag/stale,
  read-only enforcement, concurrent writes.
- **Go API**: `httptest` + `t.TempDir()` for every endpoint, SPA fallback, error codes.
- **Frontend**: `svelte-check`, Vitest for `money.ts` and URL encoding; optional
  component tests.
- Optional later: Playwright happy-path (create → add expense → edit → delete → archive).

---

## 10. Milestones

1. Scaffold Go module, Vite/Svelte app, repo layout, `mise.toml` (pinned tools + all tasks).
2. `internal/budget`: money, parse/render, validation, totals + tests.
3. `internal/store`: listing, atomic rewrite, rename/archive, etag, read-only + tests.
4. `internal/api`: handlers, middleware, embedded SPA fallback + tests.
5. Frontend shell: tokens, fonts, icons, router, API/money clients.
6. Screens: All Budgets, Budget Tracker, Budget Setup (create/edit/archive).
7. PWA manifest/icons and mobile polish.
8. Dockerfile, compose, README.
9. Hardening: warnings UX, stale-edit handling, empty/error states, accessibility.

---

## 11. Explicit trade-offs

- **Full rewrite** means hand-written comments, blank-line layout, and unknown header
  keys disappear on the next UI save. Blocking writes while warnings exist prevents
  losing malformed entries, but comments are still dropped. Back up the data directory
  (host `/home/kyle/moneypot/data` for the container) if the files matter as documents.
- **No auth**: anyone who can reach the port can read/write budgets. The default
  `0.0.0.0` bind is for LAN phone access; do not expose it to the internet as-is.
- **No offline**: the PWA is installable but useless without the server.
- **USD/CLP only**: other currency codes are rejected/warned.
- **No currency conversion**, no combined totals across currencies, no monthly resets,
  no income UI, no dark mode, no search/pagination/filtering.
- **Scratch image** has no shell/curl; debugging relies on logs and the healthcheck
  subcommand.

---

## 12. Defaults assumed in this plan (change before implementation if needed)

- Port **8002**; env `DATA_DIR` and `LISTEN_ADDR`.
- API uses minor-unit integers; `If-Match` content-hash concurrency.
- Note cap 500 runes; request body cap 64 KB; budget file cap 1 MB.
- Archive destination `data/archive/<name>.txt` with numeric suffixes.
- Home sorted by file mtime desc; no aggregate totals (matches reference).
- `% used` clamped at 0; over-budget allowed past 100%.
- Container user `1000:1000`; no HEALTHCHECK shell, healthcheck via subcommand.
- Container data is a host bind mount at `/home/kyle/moneypot/data`; no Docker
  volume and no anonymous volume. `mise run docker:data` creates/chowns it.
- No dark mode (despite the reference's unused `darkMode: 'class'`).
