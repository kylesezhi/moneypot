# Moneypot — Task Breakdown

Derived from [`PLAN.md`](./PLAN.md). Tasks are ordered and deliberately small: each one
should be a single commit-sized change with a check that can be run (or performed) before
moving on. Later tasks assume earlier tasks are complete unless a dependency is called out.

**Conventions**

- Work top to bottom through a phase, then run the phase gate.
- `Verify` is the minimum proof the task is done. Prefer the narrowest command/test.
- Backend money is `int64` minor units. API entry amounts are **signed** (`-` = spend,
  `+` = credit). The expense UI sends `-cost` and preserves the original sign when editing.
- Any manual browser check uses a fresh `DATA_DIR` fixture, for example
  `mkdir -p /tmp/moneypot-data && DATA_DIR=/tmp/moneypot-data mise run serve`.

---

## Phase 0 — Repository and toolchain

### Gate

`mise run setup && mise run build` succeeds and produces `bin/moneypot` and `web/dist/`.

- [x] **T0.1 — Add repo hygiene files**
  - Add `.gitignore` (`bin/`, `data/`, `web/node_modules/`, `web/dist/`, `.DS_Store`,
    `*.log`) and `.editorconfig` (LF, UTF-8, 2-space web / tabs Go).
  - Verify: `git status --short` does not list build output or dependencies.

- [x] **T0.2 — Add `mise.toml` with pinned tools, env, and task stubs**
  - `go = "1.23"`, `node = "22"`; `DATA_DIR = "./data"`,
    `LISTEN_ADDR = "127.0.0.1:8002"`.
  - Add every task from PLAN §8: `setup`, `dev`, `serve`, `build`, `web:build`, `test`,
    `lint`, `fmt`, `docker:data`, `docker:build`, `docker:up`, `clean`.
  - Verify: `mise trust && mise install && mise tasks` lists all tasks, and
    `mise exec -- go version` / `mise exec -- node --version` show Go 1.23.x / Node 22.x.

- [x] **T0.3 — Initialize the Go module and binary skeleton**
  - `go mod init moneypot`; add `cmd/moneypot/main.go` with a minimal `main`.
  - Verify: `go build ./... && go vet ./...`.

- [x] **T0.4 — Scaffold Svelte + TypeScript + Vite in `web/`**
  - Add `package.json`, `vite.config.ts`, `tsconfig.json`, `svelte.config.js`,
    `index.html`, `src/main.ts`, `src/App.svelte`, and `package-lock.json`.
  - Scripts: `dev`, `build`, `preview`, `check` (svelte-check), `test` (`vitest run`),
    `lint`, `format`, `format:check`.
  - Configure Vite `server.proxy` for `/api` and `/healthz` → `127.0.0.1:8002`.
  - Verify: `npm --prefix web ci && npm --prefix web run build` creates
    `web/dist/index.html`; `npm --prefix web run check` passes.

- [x] **T0.5 — Add lint and format configuration**
  - ESLint (flat config) for TS/Svelte, Prettier with the Svelte plugin, and ignore files.
  - Verify: `npm --prefix web run lint && npm --prefix web run format:check` pass.

- [x] **T0.6 — Add Tailwind 3.4 and port the reference design tokens**
  - Install `tailwindcss@3.4`, `postcss`, `autoprefixer`; configure `content` paths.
  - Port colors, radii, spacing, font families, type scale, and transitions from
    `reference/all_budgets.html` into `web/tailwind.config.js`. Use **Spline Sans Mono**
    for `mono` per PLAN (the reference has a stale value).
  - Add `src/app.css` with Tailwind layers and the base surface/body styles.
  - Verify: `npm --prefix web run build`, then
    `grep -o "rgb(0 69 38" web/dist/assets/*.css` and
    `grep -o "Plus Jakarta Sans" web/dist/assets/*.css` find the compiled tokens.

- [x] **T0.7 — Confirm the baseline pipeline**
  - Run the full first-build path on a clean checkout state.
  - Verify: `mise run setup && mise run build` succeeds; `bin/moneypot` and
    `web/dist/index.html` exist.

---

## Phase 1 — `internal/budget`: money, parsing, rendering, totals

### Gate

`go test -race ./internal/budget/...` passes, including parser/renderer table tests and
round-trip/idempotence tests.

- [x] **T1.1 — Define currencies and exponents**
  - Add `internal/budget/money.go`: `Currency` type, `USD`, `CLP`, `Valid()`,
    `Exponent()` (USD 2, CLP 0).
  - Verify: `go test ./internal/budget -run TestCurrency` covers both currencies and an
    invalid code.

- [x] **T1.2 — Implement exact decimal → minor-unit parsing**
  - `ParseMinor(s string, exponent int) (int64, error)`: optional sign, digits, optional
    fraction; no exponent notation; reject empty, negative precision, extra decimals, and
    int64 overflow. Accept fewer decimals than the exponent.
  - Verify: table tests for `"1250"`, `"1250.5"`, `"1250.50"`, `"-145.00"`, `"+4"`,
    `".5"`, `"1."`, `"1.234"` (USD), `"1.5"` (CLP), and oversized input.

- [x] **T1.3 — Implement canonical minor-unit → decimal formatting**
  - `FormatMinor(minor int64, exponent int) string`: fixed exponent digits, leading `-`
    only for negatives, safe for `math.MinInt64`.
  - Verify: tests assert `125000/2 == "1250.00"`, `600000/0 == "600000"`,
    `-11200/0 == "-11200"`, `-8500/2 == "-85.00"`.

- [x] **T1.4 — Define core domain types**
  - Add `internal/budget/budget.go`: `Entry{Index, Date, Amount, Note}`, `Warning{Line,
    Message}`, `Budget{Name, Max, Currency, Entries, Warnings, UpdatedAt}`, and
    `ReadOnly()` = any warnings present. Add API-facing summary/totals types as needed.
  - Verify: `go test ./internal/budget` compiles and a small test asserts `ReadOnly()` is
    false for a clean budget and true once a warning exists.

- [x] **T1.5 — Implement budget-name validation**
  - `ValidateName(name string) (string, error)`: trim; 1–100 chars; reject `/`, `\`, NUL,
    control chars, `.`, `..`, leading dot; return the trimmed canonical name.
  - Verify: table tests for valid names (`Groceries`, `Café 2026`) and rejected names
    (`""`, `" . "`, `".hidden"`, `"a/b"`, 101 chars).

- [x] **T1.6 — Implement date and note validation**
  - `ValidateDate` accepts only real `YYYY-MM-DD` calendar dates (reject `2026-02-30`).
    `ValidateNote` trims and enforces ≤500 runes; control characters are rejected.
  - Verify: table tests including leap day `2024-02-29`, invalid `2025-02-29`, and a
    501-rune note.

- [x] **T1.7 — Implement header parsing**
  - Parse `key: value` lines with lowercase keys; require `max` and `currency`; validate
    max `> 0` at the currency exponent, currency in `USD`/`CLP`. Missing/invalid required
    headers produce line-referenced warnings and a read-only budget. Unknown header keys
    produce warnings. Duplicate keys are warnings (do not silently pick a value).
  - Verify: `TestParseHeaders` covers clean, missing max, missing currency, unknown key,
    duplicate key, bad number, zero max, bad currency, and over-precision max.

- [x] **T1.8 — Implement entry-line parsing**
  - Parse `<date><whitespace><amount><whitespace><note?>`; validate date, signed non-zero
    amount, precision ≤ currency exponent, note ≤500 runes. Emit a warning with the line
    number for every skipped/malformed line. If the currency header is invalid, parse
    amounts leniently (the budget is already read-only).
  - Verify: `TestParseEntries` covers negative/positive amounts, empty note, spaces in the
    note, bad dates, zero amount, over-precision, extra whitespace, and garbage lines.

- [x] **T1.9 — Implement full-file parsing edge cases**
  - `Parse(io.Reader, name)` strips a UTF-8 BOM, accepts CRLF, ignores blank lines and
    `#` comments, keeps entry order/index, and records all warnings. Writes never happen
    from this layer.
  - Verify: `TestParseFile` fixtures for BOM+CRLF, comments, blank lines, a comment-only
    file, entries before/without headers, and a malformed line after valid entries.

- [x] **T1.10 — Implement canonical rendering**
  - `Render(b Budget) ([]byte, error)`: `max`, `currency`, blank line, then entries sorted
    by date ascending with a **stable** sort. Use LF, two spaces between fields, canonical
    decimal formatting, trimmed notes. Drop comments. Return an error instead of rendering
    a budget with warnings.
  - Verify: `TestRender` asserts byte-for-byte output for the PLAN example, equal-date
    stability, decimal canonicalization, and refusal when warnings exist.

- [x] **T1.11 — Implement totals and percentage math**
  - `Totals`: `spent = -sum(amounts)`, `remaining = max - spent`, `overBudget`, and
    `percentUsed = max(0, round(spent/max*100))` using integer/overflow-safe math. Handle
    net credits and negative spent. `spent` may be negative.
  - Verify: table tests for under budget, exactly max, 87% rounding, over 100%, net credit
    making `remaining > max`, empty ledger, and large values near int64 limits.

- [x] **T1.12 — Add parse → render → parse round-trip tests**
  - Assert idempotence for clean budgets, including comments/CRLF/extra spaces being
    normalized once, and that entry indexes/dates/amounts/notes survive.
  - Verify: `go test ./internal/budget -run 'TestRoundTrip|TestIdempotent'`.

- [x] **T1.13 — Run the budget-package gate**
  - Verify: `go test -race ./internal/budget/...` and `go vet ./internal/budget/...`.

---

## Phase 2 — `internal/store`: files, atomic writes, mutations

### Gate

`go test -race ./internal/store/...` passes, including concurrency, stale-etag,
read-only, rename, and archive tests.

- [x] **T2.1 — Create the store skeleton and error model**
  - `internal/store/store.go`: `Store{dir, mu}`, `New(dir)` creates the directory, and
    sentinel/typed errors for not-found, already-exists, stale, read-only, invalid input,
    and file-too-large. Add `resolvePath` using immediate children only and
    case-insensitive name matching.
  - Verify: `TestNewStore` creates a temp dir; `TestResolve` finds `Groceries.txt` from
    `groceries` and rejects missing/ambiguous names.

- [x] **T2.2 — Implement atomic writes and etags**
  - Write a temp file in the target directory, `fsync`, rename over the target, then
    best-effort directory `fsync`. Serialize with the store mutex. Compute
    `etag = "sha256:" + hex(sha256(content))`.
  - Verify: `TestAtomicWrite` leaves no temp files, replaces content, sets a stable etag
    for identical bytes, and changes it when bytes change.

- [x] **T2.3 — Implement `List` summaries**
  - Read immediate `*.txt` children only; ignore dotfiles, `archive/`, directories, and
    other extensions. Parse each file fully to compute totals, entry count, warnings,
    read-only, etag, and `UpdatedAt` from mtime. Sort by mtime descending.
  - Verify: `TestList` builds fixtures with nested/ignored files and asserts names, order,
    totals, warning counts, and that malformed budgets are marked read-only.

- [x] **T2.4 — Implement `Load` budget details**
  - Return the parsed budget, entries with indexes, warnings, etag, mtime, and resolved
    canonical name. Reject files over 1 MB with the file-too-large error.
  - Verify: `TestLoad` covers clean, warning, missing, case-insensitive, and oversized
    files.

- [x] **T2.5 — Implement `Create`**
  - Validate name/max/currency; enforce case-insensitive uniqueness; write the canonical
    empty header file atomically; return the created budget + etag.
  - Verify: `TestCreate` covers success, duplicate with different case, invalid names,
    zero/over-precision max, and bad currency; assert no partial file on failure.

- [x] **T2.6 — Implement `AddEntry`**
  - Under lock: load + parse, reject warnings/read-only, check `If-Match` etag, validate
    the signed non-zero amount/date/note, append, render sorted, atomic-write, return the
    updated budget + new etag. Preserve stable order for equal dates.
  - Verify: `TestAddEntry` covers success, same-date ordering, invalid entries, stale
    etag, read-only file, and no mutation on failure.

- [x] **T2.7 — Implement `UpdateEntry`**
  - Patch `date`, `amount`, and/or `note` by file-order index; keep unspecified fields;
    validate; rewrite sorted; enforce etag + read-only. Out-of-range indexes return
    not-found.
  - Verify: `TestUpdateEntry` covers each partial patch, full patch, sign preservation,
    index bounds, stale etag, and read-only.

- [x] **T2.8 — Implement `DeleteEntry`**
  - Delete by file-order index under the same etag/read-only rules; rewrite; return the
    new etag. Out-of-range index is not-found.
  - Verify: `TestDeleteEntry` covers success, first/last entry, bounds, stale etag, and
    read-only.

- [x] **T2.9 — Implement budget update and rename**
  - `Update(name, etag, newName?, max?)`: max changes rewrite content and therefore
    require a clean parse + matching etag; rename is an atomic file move that works for
    read-only budgets. Add `.txt` automatically, strip a supplied `.txt`, handle
    case-only renames, reject collisions case-insensitively, and make combined
    max+rename atomic.
  - Verify: `TestUpdateBudget` covers max-only, rename-only, combined, case-only,
    collision, missing source, read-only rename, and stale max update.

- [x] **T2.10 — Implement archive**
  - Move to `archive/<name>.txt`, creating `archive/` as needed. On collision use `-2`,
    `-3`, … before `.txt`. Archive works for read-only budgets and removes the budget from
    `List`.
  - Verify: `TestArchive` covers normal archive, repeated archives of the same name,
    read-only archive, and re-creating a budget after archiving.

- [x] **T2.11 — Enforce read-only semantics**
  - Ensure all content writes (`AddEntry`, `UpdateEntry`, `DeleteEntry`, max update) return
    read-only when any parse warning exists, while rename/archive still work. No bytes may
    change on rejection.
  - Verify: `TestReadOnly` compares file bytes before/after each rejected mutation.

- [x] **T2.12 — Enforce stale-etag semantics**
  - Every content mutation verifies `If-Match` against the current file hash. A hand edit
    between load and save returns stale and leaves the file untouched.
  - Verify: `TestStale` simulates an external write, then asserts stale for add/edit/delete/
    max, and success after reloading the new etag.

- [x] **T2.13 — Add concurrency tests**
  - Hammer the store with concurrent adds (same and refreshed etags), creates, renames, and
    archives. Assert no corrupt files, no lost successful writes, and clean stale errors.
  - Verify: `go test -race ./internal/store -run TestConcurrent` passes repeatedly
    (`-count=10`).

- [x] **T2.14 — Add store edge-case coverage**
  - Cover missing files, permission errors where practical, 1 MB cap, non-UTF8 bytes,
    empty files, ignored directory entries, and mtime ordering ties.
  - Verify: `go test -race ./internal/store/... && go vet ./internal/store/...`.

---

## Phase 3 — `internal/api` and the Go entrypoint

### Gate

`go test -race ./internal/api/...` passes; a manual serve + Vite proxy smoke test works.

- [x] **T3.1 — Create the API server skeleton**
  - `internal/api/server.go`: `New(store, webFS, logger)` returns an `http.Handler` using
    Go 1.23 `net/http` patterns. Register `GET /healthz` and an `/api/` stub tree.
  - Verify: `TestHealthz` returns 200 with a small JSON body.

- [x] **T3.2 — Add JSON and error helpers**
  - `writeJSON`, request decoding with unknown-field rejection, and the error envelope
    `{error:{code,message,details?}}`. Define stable codes/mappings: `invalid`,
    `not_found`, `conflict`, `stale`, `read_only`, `too_large`, `internal`.
  - Verify: `TestErrorEnvelope` asserts status/body for each mapped store error and for
    malformed JSON.

- [x] **T3.3 — Add middleware**
  - Request logging with `slog` (method, path, status, duration), security headers
    (`X-Content-Type-Options: nosniff`, referrer policy, CSP), panic recovery, and a 64 KB
    request body limit via `http.MaxBytesReader`.
  - Verify: `TestMiddleware` asserts headers, a 413 for an oversized body, recovery from a
    panicking handler, and that a log line is emitted.

- [x] **T3.4 — Implement `GET /api/budgets`**
  - Return summaries sorted by mtime desc, including warnings/read-only/etag and totals.
  - Verify: `TestListBudgets` creates fixtures with `t.TempDir()` and asserts the JSON
    shape, order, and empty array (not `null`) when no budgets exist.

- [x] **T3.5 — Implement `POST /api/budgets`**
  - Decode `{name,max,currency}`; map validation to 400, duplicate to 409, success to 201
    with the detail body and `Location` header.
  - Verify: `TestCreateBudget` covers success, duplicate case, bad currency, bad name, and
    non-positive max.

- [x] **T3.6 — Implement `GET /api/budgets/{name}`**
  - URL-decode the name; return the full detail with entries, warnings, `readOnly`, and
    etag. Missing → 404.
  - Verify: `TestGetBudget` covers clean/warning/read-only details, encoded names, and 404.

- [x] **T3.7 — Implement `PATCH /api/budgets/{name}`**
  - Accept `{newName?, max?}`; reject `currency` and unknown fields. Require `If-Match`
    when `max` is present; allow rename-only without a body rewrite. Map stale → 409
    `stale`, read-only max → 409 `read_only`, rename conflict → 409 `conflict`.
  - Verify: `TestPatchBudget` covers rename, max, combined, currency rejection, stale,
    read-only, missing, and case-only rename.

- [x] **T3.8 — Implement `DELETE /api/budgets/{name}` as archive**
  - Archive and return 204; missing → 404; read-only archives succeed.
  - Verify: `TestArchiveBudget` checks 204, file location, collision suffix, and that the
    next list omits the budget.

- [x] **T3.9 — Implement `POST /api/budgets/{name}/entries`**
  - Decode `{date,amount,note}`, require `If-Match`, map stale/read-only/validation, return
    201 (or 200) with the updated detail + new etag.
  - Verify: `TestAddEntry` covers success, same-date ordering, stale, read-only, invalid
    date/amount/note, and a missing budget.

- [x] **T3.10 — Implement `PATCH /api/budgets/{name}/entries/{index}`**
  - Decode partial `{date?,amount?,note?}`; require `If-Match`; use the file-order index.
  - Verify: `TestPatchEntry` covers each field, combined patch, stale, read-only, invalid
    index, and malformed JSON.

- [x] **T3.11 — Implement `DELETE /api/budgets/{name}/entries/{index}`**
  - Require `If-Match`; return 204; map stale/read-only/bad index.
  - Verify: `TestDeleteEntry` covers success, stale, read-only, negative/non-numeric/
    out-of-range index, and a missing budget.

- [x] **T3.12 — Add `If-Match` parsing and API error-table tests**
  - Centralize etag parsing (`quotes`/weak tags rejected or normalized) and assert the
    complete status/code matrix for every endpoint.
  - Verify: `go test ./internal/api -run 'TestIfMatch|TestErrorMatrix'`.

- [x] **T3.13 — Implement embedded SPA serving**
  - Add `web/embed.go` (package `web`) with `//go:embed all:dist`, pass its FS to the API.
    Serve hashed assets with long immutable caching, `index.html` with `no-cache`, and
    `index.html` for non-API deep links. Unknown `/api/*` and missing assets return 404,
    never the SPA.
  - Verify: `TestSPA` with `fstest.MapFS` covers `/`, `/b/Groceries`, `/new`, missing
    asset, unknown API path, and cache headers. Dev keeps a `web/dist/.gitkeep` so `go
    build` works before the first web build.

- [x] **T3.14 — Wire `cmd/moneypot/main.go`**
  - Read `DATA_DIR` (default `./data`) and `LISTEN_ADDR` (default `0.0.0.0:8002`), create
    the data dir, construct store/API, log startup, warn loudly on non-loopback bind, and
    support graceful shutdown on SIGINT/SIGTERM.
  - Verify: `DATA_DIR=/tmp/mp LISTEN_ADDR=127.0.0.1:8002 mise run serve`, then
    `curl -fsS http://127.0.0.1:8002/healthz` returns 200; Ctrl-C exits cleanly.

- [x] **T3.15 — Add the `healthcheck` subcommand**
  - `moneypot healthcheck` calls `http://127.0.0.1:8002/healthz` and exits 0/1 without a
    shell or curl. Reuse the same logic the container will call.
  - Verify: with the server running, `go run ./cmd/moneypot healthcheck` exits 0; stopped,
    it exits non-zero.

- [x] **T3.16 — Verify the Vite proxy dev loop**
  - Run `mise run serve` and `mise run dev` in separate shells.
  - Verify: `curl -fsS http://127.0.0.1:5173/healthz` and
    `curl -fsS http://127.0.0.1:5173/api/budgets` reach the Go server; a browser at
    `:5173` shows the SPA shell.

- [x] **T3.17 — Run the backend gate**
  - Verify: `go test -race ./... && go vet ./...`.

---

## Phase 4 — Frontend foundation

### Gate

`npm --prefix web run check && npm --prefix web run test && npm --prefix web run build`
passes; the app shell renders at `:5173` with no external asset requests.

- [x] **T4.1 — Add API TypeScript types**
  - `web/src/lib/types.ts`: `Currency`, `BudgetSummary`, `BudgetDetail`, `Entry`,
    `Warning`, `ApiError` matching PLAN §5. Keep money as `number` (minor units) but never
    do fractional arithmetic.
  - Verify: `npm --prefix web run check`.

- [x] **T4.2 — Implement and test `lib/money.ts`**
  - Exact decimal string → minor units, minor units → display string:
    `$1,250.00`, `CLP $600.000`, `-$85.00`, `-CLP $11.200`; parse the user-entered
    positive cost with the selected currency exponent; reject excess precision.
  - Verify: `npm --prefix web run test -- money` covers grouping, zero, negatives, USD/CLP,
    invalid/huge input, and no float drift (e.g. `0.1 + 0.2` style cases).

- [x] **T4.3 — Implement `lib/api.ts`**
  - Typed methods for every endpoint; `encodeURIComponent` names; send `If-Match` on
    mutations; parse the error envelope into a typed error with `code` and `status`;
    expose a stale hook/callback so screens can reload.
  - Verify: Vitest with a mocked `fetch` asserts encoded URLs (spaces/unicode), headers,
    JSON bodies, 409 code surfacing, and stale callback invocation.

- [x] **T4.4 — Implement the history-API router**
  - Routes `/`, `/new`, `/b/:name`, `/b/:name/edit`, plus not-found. Decode params, handle
    back/forward and direct deep links.
  - Verify: unit tests for route matching/decoding and a manual back/forward check.

- [x] **T4.5 — Add the toast store and toast component**
  - Tiny sessionless store for errors/success; auto-dismiss with a manual close.
  - Verify: `npm --prefix web run check`; manual trigger from a temp button.

- [x] **T4.6 — Add self-hosted WOFF2 fonts**
  - Add Plus Jakarta Sans 600/700, Instrument Sans 400/500/600, and Spline Sans Mono
    500/600 subsets; define `@font-face` with local paths and `font-display: swap`.
  - Verify: `npm --prefix web run build`,
    `grep -R "fonts.googleapis\|fonts.gstatic\|Material Symbols" web/dist web/src` is empty,
    and the built CSS references the local font files.

- [x] **T4.7 — Add inline SVG icon components**
  - Add, close, tune, arrow_back, info, archive/delete. No icon font and no CDN.
  - Verify: `grep -R "material-symbols\|material-icons" web/src web/dist` is empty; icons
    render at the expected sizes.

- [x] **T4.8 — Add the global layout shell**
  - `max-w-md`, safe-area insets, background/surface, base typography, focus-visible rings,
    and a top bar slot. Keep the reference's mobile proportions.
  - Verify: manual check at 390×844 and desktop width; no horizontal scroll.

- [x] **T4.9 — Build the base UI components**
  - Button (primary/secondary/danger/disabled, 44px targets), Card, Field, and Currency
    toggle. Port copy/tokens from the reference.
  - Verify: a temporary demo route or gallery renders every state; `check`/`build` pass.

- [x] **T4.10 — Build the meter and banner components**
  - Progress meter with over-budget state/colors, warning banner, error banner, and
    over-budget alert with “Exceeding by …”.
  - Verify: manual states at 0%, 50%, 100%, 120%, and with a warnings array.

- [x] **T4.11 — Build the modal component**
  - Focus trap, initial focus, Escape close, backdrop click, `aria-modal`, labelled title,
    and restore focus on close.
  - Verify: keyboard-only manual test (Tab cycles, Shift+Tab cycles, Escape returns focus).

- [x] **T4.12 — Assemble the app shell and placeholder screens**
  - Wire the router to placeholder All Budgets/Tracker/Setup/Not Found views with the top
    bar and toast host.
  - Verify: direct navigation to each route and refresh works under Vite; `check`/`build`
    pass.

---

## Phase 5 — Screens

### Gate

The manual happy path works against the Go server: create → add expense → edit expense →
delete expense → edit max/rename → archive, with data visible in `DATA_DIR`.

- [x] **T5.1 — Implement All Budgets data loading**
  - Fetch on mount, show loading/empty/error states, and refetch after returning from
    mutations.
  - Verify: with 0 budgets the empty state appears; with fixtures the cards render; stopping
    the server shows the error state.

- [x] **T5.2 — Implement the budget card**
  - Name, `% used`, remaining (negative when over), “spent of max”, item count, over-budget
    banner, and “needs attention” badge for warnings. Use `money.ts` for all amounts.
  - Verify: fixture budgets for USD/CLP/under/over/credit/warning render exactly as the
    reference copy/tokens.

- [x] **T5.3 — Add the empty state and New budget CTA**
  - “No budgets yet” + primary action linking to `/new`; header count “N active budgets”
    (singular/plural).
  - Verify: manual check with zero and one budget.

- [x] **T5.4 — Implement the Budget Tracker header and hero**
  - Fetch detail; render name, “Edit limit”, remaining/negative amount, `% used`, “spent of
    max”, over-budget alert, and warnings/header-error banner.
  - Verify: fixtures for clean, over-budget, and warning/invalid-header budgets.

- [x] **T5.5 — Implement the Record expense form**
  - Description required, date defaults to today, cost positive `> 0` with
    `inputmode="decimal"`; convert to negative minor units; POST with etag; reload detail;
    show field errors and API errors.
  - Verify: add a USD and a CLP expense; verify amounts/precision, today default, disabled
    submit while invalid, and the file contents after save.

- [x] **T5.6 — Implement the expenses list**
  - Newest first (date desc, newest-appended first on ties), note, `Dec 12, 2026` date,
    formatted amount, and `×` button. Keep each row's file-order `index` for mutations.
  - Verify: fixture with equal dates and mixed signs renders in the expected order and the
    network mutation for a row uses its original index.

- [x] **T5.7 — Implement the edit-expense modal**
  - Row tap opens a prefilled note/date/amount modal; save sends a PATCH; cancel makes no
    request; preserve the original amount sign for hand-added credits.
  - Verify: edit note/date/amount individually and together; verify the file and list update;
    Escape/Cancel works.

- [x] **T5.8 — Implement delete confirmation**
  - `×` opens a confirmation modal naming the expense; confirm DELETEs by index then reloads;
    cancel makes no request.
  - Verify: delete first/middle/last row; confirm the file loses only that line and totals
    update.

- [x] **T5.9 — Implement read-only tracker behavior**
  - When warnings/invalid header exist: show the warning banner with file-fix guidance and
    disable add/edit/delete controls. Allow navigation to edit (rename) and archive.
  - Verify: hand-malform a file (bad date + unknown key); reload shows the banner and
    disabled controls; fix the file and reload restores editing.

- [x] **T5.10 — Implement Budget Setup create form**
  - Name, USD/CLP currency toggle, limit, “Soft limit tracking” info note, validation
    (unique name, limit > 0, name rules), and currency-exponent-aware limit input.
  - Verify: invalid name/limit/precision show inline errors; toggle changes the limit
    hint/display.

- [x] **T5.11 — Wire create submission**
  - POST create, then navigate to `/b/:name`; surface 409 duplicate and API errors without
    losing form state.
  - Verify: create a USD and a CLP budget; files appear in `DATA_DIR`; duplicate case-insensitive
    name is rejected.

- [x] **T5.12 — Implement Budget Setup edit mode**
  - Preload on `/b/:name/edit`; show currency read-only; allow max edit and rename; send
    PATCH with the current etag; navigate to the possibly renamed tracker.
  - Verify: max-only, rename-only, and combined edits; case-only rename; duplicate name
    error; currency cannot change in the request.

- [x] **T5.13 — Implement the archive danger zone**
  - “Archive budget” with confirmation; DELETE archives; navigate home; 404/stale errors
    handled.
  - Verify: archive a budget; it disappears from home and appears under `data/archive/`;
    archiving the same name again gets `-2`.

- [x] **T5.14 — Add not-found and error states**
  - Not-found view for unknown routes/budgets; retry actions for load errors; no blank
    screens.
  - Verify: `/nope`, `/b/does-not-exist`, and server-stopped states.

- [x] **T5.15 — Mobile and accessibility polish**
  - 44px targets, safe-area padding, labelled inputs, `aria-live` errors/toasts, focus
    rings, reduced-motion-friendly meter transitions, and no horizontal scrolling.
  - Verify: keyboard-only and 390px-width manual pass; run
    `npm --prefix web run check`.

- [x] **T5.16 — Run the end-to-end manual happy path**
  - Verify: create → add USD expense → add CLP expense (separate budget) → edit → delete →
    edit max → rename → archive, checking `DATA_DIR` after each step. Run
    `mise run test`.

---

## Phase 6 — PWA and mobile delivery

### Gate

The built app is installable, references only local assets, and deep links work when served
by the Go binary.

- [x] **T6.1 — Add the web app manifest**
  - `web/public/manifest.webmanifest`: name Moneypot, short name, `display: standalone`,
    `start_url: "/"`, theme/background colors, icons.
  - Verify: `npm --prefix web run build` copies it to `web/dist/`; JSON parses.

- [x] **T6.2 — Add app icons**
  - 192, 512, maskable, and apple-touch icons in `web/public/icons/`.
  - Verify: manifest icon URLs resolve; each file opens and has the expected dimensions.

- [x] **T6.3 — Add PWA/meta tags to `index.html`**
  - Manifest link, theme-color, apple touch icon, viewport-fit=cover, title/description.
  - Verify: built `index.html` contains the tags; no service worker is registered.

- [x] **T6.4 — Verify the no-CDN, no-service-worker constraint**
  - Verify: `grep -R "https://\|http://" web/dist --include='*.html' --include='*.css' --include='*.js'`
    shows no third-party asset/CDN URLs (localhost/API references excepted), and
    `grep -R "serviceWorker\|navigator.serviceWorker" web/src web/dist` is empty.

- [x] **T6.5 — Verify PWA delivery through the Go binary**
  - Build, serve `web/dist` via the binary, and open `/manifest.webmanifest`, an icon, `/`,
    and `/b/<name>` directly.
  - Verify: all return 200 with correct cache headers; deep links return the SPA; install
    prompt/browser installability criteria are met.

---

## Phase 7 — Docker and documentation

### Gate

`mise run docker:build` and `mise run docker:up` work; the image is ~10–15 MB, runs
non-root, persists to the host directory `/home/kyle/moneypot/data`, and passes the
subcommand healthcheck.

- [x] **T7.1 — Add the frontend Docker stage**
  - `node:22-alpine`: copy `web/package.json` + lock, `npm ci`, copy sources, `npm run
    build`.
  - Verify: `docker build --target` (or the full build) produces `web/dist` with the
    manifest/assets.

- [x] **T7.2 — Add the Go build and scratch runtime stages**
  - `golang:1.23-alpine`: copy `web/dist`, `CGO_ENABLED=0 go build -trimpath
    -ldflags="-s -w"`. Final `scratch`: binary only, `USER 1000:1000`,
    `DATA_DIR=/data`, `LISTEN_ADDR=0.0.0.0:8002`, `EXPOSE 8002`. Declare **no**
    `VOLUME` so Docker never creates an anonymous data volume.
  - Verify: `mise run docker:build`; `docker image inspect moneypot` shows user 1000 and
    the final image has no shell or volume.

- [x] **T7.3 — Add `.dockerignore`**
  - Ignore `.git`, `node_modules`, `web/dist`, `data`, and local build output.
  - Verify: build context size is small (`docker build` output shows no node_modules/data).

- [x] **T7.4 — Add `compose.yaml`**
  - `ports: "8002:8002"`, `volumes: /home/kyle/moneypot/data:/data`,
    `restart: unless-stopped`, and a healthcheck calling `moneypot healthcheck`. The
    absolute host path makes the data a normal host directory that is easy to back up.
    Add a `docker:data` mise task to create and chown it, and make `docker:up` depend on
    that task.
  - Verify: `docker compose config` is valid.

- [x] **T7.5 — Smoke-test the container**
  - `mise run docker:data` (or `mkdir -p /home/kyle/moneypot/data && chown 1000:1000
    /home/kyle/moneypot/data`); build/up; create and mutate a budget through the API;
    restart the container and confirm persistence; inspect health.
  - Verify: `curl /healthz`, `docker inspect` health status is healthy, image size
    ~10–15 MB, and `/home/kyle/moneypot/data` contains the budget files.

- [x] **T7.6 — Write the README bootstrap and task table**
  - `mise trust && mise run setup`; the dev/serve/build/test/lint/docker task table
    including `docker:data`; two-terminal dev loop; CI/local parity command.
  - Verify: follow the README on a clean clone state; commands match `mise tasks`.

- [x] **T7.7 — Document format, storage, backup, and exposure**
  - File format grammar/canonical rewrite, malformed-file behavior, `DATA_DIR`, backup via
    `cp -a /home/kyle/moneypot/data …` for the container (or `cp -a data` locally), archive
    semantics, the host bind mount, no-auth warning for non-loopback binds, and PWA
    online-only behavior.
  - Verify: a reader can hand-create a valid budget file and back up/restore data using
    only the README.

---

## Phase 8 — Hardening and final acceptance

### Gate

`mise run setup && mise run test && mise run build` passes from a clean state, then the
acceptance checklist below is completed against the built binary and Docker image.

- [x] **T8.1 — Audit stale-edit handling**
  - Every mutation surfaces 409 `stale` as a “file changed, reloaded” toast and refetches
    instead of clobbering.
  - Verify: hand-edit a file while a screen is open, then add/edit/delete from the UI; the
    external edit is preserved and the UI reloads.

- [x] **T8.2 — Audit warnings/read-only handling**
  - Parse warnings and invalid headers are visible on home and tracker; content controls
    are disabled; rename/archive remain available; fixing the file restores editing.
  - Verify: fixtures for unknown header, bad date, bad amount, missing max, missing
    currency, and invalid currency.

- [x] **T8.3 — Audit empty/loading/error states**
  - All screens have initial loading, empty, API-error, 404, and stale states with retry
    where useful.
  - Verify: stop the server, use unknown routes/names, and use an empty data dir.

- [x] **T8.4 — Audit accessibility and mobile behavior**
  - Keyboard-only flows, screen-reader labels, focus trap/restore, contrast, 44px targets,
    safe areas, and no horizontal scroll.
  - Verify: manual keyboard + 390px pass; no browser console errors/warnings.

- [x] **T8.5 — Audit data safety**
  - Confirm atomic temp+fsync+rename, 1 MB file cap, 64 KB body cap, writes blocked while
    warnings exist, comments dropped only on clean rewrite, and no floats in money paths.
  - Verify: code grep + the relevant store/API tests; kill the server during a write and
    confirm no truncated budget file.

- [x] **T8.6 — Run the complete verification suite**
  - Verify: `mise run fmt && mise run lint && mise run test && mise run build` from a
    clean `bin/`/`web/dist/` state; `git diff --exit-code` after `fmt`.

- [ ] **T8.7 — Run the final Docker acceptance check**
  - **Blocked in this environment:** Docker is not available. The Dockerfile,
    `compose.yaml`, and healthcheck subcommand remain as delivered in Phase 7 and
    are not re-verified here. All non-Docker acceptance work is covered by
    T8.1–T8.6 and T8.8.
  - Verify: `mise run docker:build && mise run docker:up`, healthcheck healthy, create
    budgets, `docker compose restart`, data persists in `/home/kyle/moneypot/data`,
    backup/restore via `cp -a` on that host directory.
  - Verify image size and non-root user one final time.

- [x] **T8.8 — Complete the PLAN acceptance checklist**
  - Verified against the built binary and frontend: screen copy/layout/tokens,
    USD/CLP formatting and over-budget behavior, create/add/edit/delete/rename/max/
    archive, warning and stale-edit safety, PWA manifest/deep links, and README
    accuracy. The Docker image portion is deferred to T8.7 because Docker is
    unavailable in this environment.
  - All screens match the reference layout/copy/tokens; USD/CLP formatting and over-budget
    behavior match; create/add/edit/delete/rename/max/archive all work; warnings and stale
    edits are safe; PWA manifest/deep links work; docs match reality.
  - Verify: tick every item in PLAN §2, §5, §8, and §9 that applies, and note any explicit
    trade-off accepted in PLAN §11.

---

## Suggested commit boundaries

Use one commit per task where practical; these are natural squashes if a task is too small:

1. Toolchain + scaffold (T0.1–T0.7)
2. Budget domain + tests (T1.1–T1.13)
3. Store + tests (T2.1–T2.14)
4. API + server + tests (T3.1–T3.17)
5. Frontend foundation (T4.1–T4.12)
6. Screens (T5.1–T5.16)
7. PWA (T6.1–T6.5)
8. Docker + docs (T7.1–T7.7)
9. Hardening (T8.1–T8.8)
