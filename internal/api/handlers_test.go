package api

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"moneypot/internal/budget"
)

func TestListBudgets(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodGet, "/api/budgets", "", nil)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
			t.Errorf("body = %q, want empty array", got)
		}
	})

	t.Run("fixtures sorted by mtime", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Dollars", "max: 100.00\ncurrency: USD\n\n2026-12-01  -25.00  A\n2026-12-02  -25.00  B\n")
		ts.writeRaw("Pesos", "max: 1000\ncurrency: CLP\n\n2026-12-01  -1200  Over\n")

		old := time.Now().Add(-2 * time.Hour)
		newer := time.Now().Add(-time.Hour)
		if err := os.Chtimes(filepath.Join(ts.dir, "Dollars.txt"), old, old); err != nil {
			t.Fatalf("chtimes Dollars: %v", err)
		}
		if err := os.Chtimes(filepath.Join(ts.dir, "Pesos.txt"), newer, newer); err != nil {
			t.Fatalf("chtimes Pesos: %v", err)
		}

		rec := ts.request(http.MethodGet, "/api/budgets", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}

		summaries := decode[[]budget.Summary](t, rec)
		if len(summaries) != 2 {
			t.Fatalf("got %d summaries, want 2", len(summaries))
		}
		if summaries[0].Name != "Pesos" || summaries[1].Name != "Dollars" {
			t.Fatalf("order = [%s %s], want [Pesos Dollars]", summaries[0].Name, summaries[1].Name)
		}

		pesos := summaries[0]
		if pesos.Max != 1000 || pesos.Currency != budget.CLP || pesos.CurrencyExponent != 0 {
			t.Errorf("Pesos max/currency = %d/%s/%d", pesos.Max, pesos.Currency, pesos.CurrencyExponent)
		}
		if pesos.Spent != 1200 || pesos.Remaining != -200 || pesos.PercentUsed != 120 || !pesos.OverBudget {
			t.Errorf("Pesos totals = %+v, want spent 1200 remaining -200 percent 120 over true", pesos.Totals)
		}
		if pesos.EntryCount != 1 {
			t.Errorf("Pesos entryCount = %d, want 1", pesos.EntryCount)
		}
		if pesos.Etag == "" {
			t.Error("Pesos etag is empty")
		}
		if pesos.ReadOnly {
			t.Error("Pesos is unexpectedly read-only")
		}
		if pesos.Warnings == nil {
			t.Error("Pesos warnings is nil, want an empty array")
		}

		dollars := summaries[1]
		if dollars.Spent != 5000 || dollars.Remaining != 5000 || dollars.PercentUsed != 50 || dollars.OverBudget {
			t.Errorf("Dollars totals = %+v, want spent 5000 remaining 5000 percent 50", dollars.Totals)
		}
		if dollars.EntryCount != 2 {
			t.Errorf("Dollars entryCount = %d, want 2", dollars.EntryCount)
		}
	})
	t.Run("warning summary", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\nmystery: value\n\nnot an entry\n")

		rec := ts.request(http.MethodGet, "/api/budgets", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}

		summaries := decode[[]budget.Summary](t, rec)
		if len(summaries) != 1 {
			t.Fatalf("got %d summaries, want 1", len(summaries))
		}
		broken := summaries[0]
		if !broken.ReadOnly {
			t.Error("ReadOnly = false, want true")
		}
		if len(broken.Warnings) != 2 {
			t.Errorf("got %d warnings, want 2: %+v", len(broken.Warnings), broken.Warnings)
		}
		if broken.Etag == "" {
			t.Error("etag is empty")
		}
	})
}

func TestCreateBudget(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":"Groceries","max":125000,"currency":"USD"}`, nil)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %q)", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Location"); got != "/api/budgets/Groceries" {
			t.Errorf("Location = %q, want /api/budgets/Groceries", got)
		}
		if rec.Header().Get("ETag") == "" {
			t.Error("ETag header is empty")
		}

		detail := decode[budgetDetail](t, rec)
		if detail.Name != "Groceries" || detail.Max != 125000 || detail.Currency != budget.USD {
			t.Errorf("detail = %+v", detail.Summary)
		}
		if detail.CurrencyExponent != 2 {
			t.Errorf("currencyExponent = %d, want 2", detail.CurrencyExponent)
		}
		if detail.Entries == nil || len(detail.Entries) != 0 {
			t.Errorf("entries = %#v, want empty array", detail.Entries)
		}

		data, err := os.ReadFile(filepath.Join(ts.dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read created file: %v", err)
		}
		if got, want := string(data), "max: 1250.00\ncurrency: USD\n\n"; got != want {
			t.Errorf("file = %q, want %q", got, want)
		}
	})

	t.Run("duplicate case-insensitive", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 100, budget.USD)

		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":"groceries","max":100,"currency":"USD"}`, nil)
		assertError(t, rec, http.StatusConflict, codeConflict)
	})

	t.Run("bad currency", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":"Euros","max":100,"currency":"EUR"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("bad name", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":".hidden","max":100,"currency":"USD"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("non-positive max", func(t *testing.T) {
		ts := newTestServer(t, nil)
		for _, max := range []string{"0", "-100"} {
			rec := ts.request(http.MethodPost, "/api/budgets",
				`{"name":"Zero","max":`+max+`,"currency":"USD"}`, nil)
			assertError(t, rec, http.StatusBadRequest, codeInvalid)
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":"Extra","max":1,"currency":"USD","limit":2}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("no partial file on failure", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets",
			`{"name":"Bad","max":0,"currency":"USD"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)

		entries, err := os.ReadDir(ts.dir)
		if err != nil {
			t.Fatalf("read data dir: %v", err)
		}
		if len(entries) != 0 {
			t.Errorf("data dir has %d entries after failed create, want 0", len(entries))
		}
	})
}

func TestGetBudget(t *testing.T) {
	t.Parallel()

	t.Run("clean detail and encoded name", func(t *testing.T) {
		ts := newTestServer(t, nil)
		name := "Café 2026"
		created := ts.createBudget(name, 125000, budget.USD)
		ts.addEntry(name, created.Etag, "2026-12-09", -14500, "Linen rentals")

		target := "/api/budgets/" + url.PathEscape(name)
		rec := ts.request(http.MethodGet, target, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("ETag") == "" {
			t.Error("ETag header is empty")
		}

		detail := decode[budgetDetail](t, rec)
		if detail.Name != name {
			t.Errorf("name = %q, want %q", detail.Name, name)
		}
		if len(detail.Entries) != 1 {
			t.Fatalf("got %d entries, want 1", len(detail.Entries))
		}
		entry := detail.Entries[0]
		if entry.Index != 0 || entry.Date != "2026-12-09" || entry.Amount != -14500 || entry.Note != "Linen rentals" {
			t.Errorf("entry = %+v", entry)
		}
		if detail.Spent != 14500 || detail.Remaining != 110500 || detail.PercentUsed != 12 {
			t.Errorf("totals = %+v", detail.Summary.Totals)
		}
	})

	t.Run("warnings make it read-only", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\nmystery: value\n\n2026-13-01  -1.00  Bad date\n")

		rec := ts.request(http.MethodGet, "/api/budgets/Broken", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}

		detail := decode[budgetDetail](t, rec)
		if !detail.ReadOnly {
			t.Error("ReadOnly = false, want true")
		}
		if len(detail.Warnings) != 2 {
			t.Errorf("got %d warnings, want 2: %+v", len(detail.Warnings), detail.Warnings)
		}
	})

	t.Run("missing", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodGet, "/api/budgets/Nope", "", nil)
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}

func TestPatchBudget(t *testing.T) {
	t.Parallel()

	t.Run("rename only needs no etag", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"newName":"Food"}`, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if detail := decode[budgetDetail](t, rec); detail.Name != "Food" {
			t.Errorf("name = %q, want Food", detail.Name)
		}

		if _, err := os.Stat(filepath.Join(ts.dir, "Food.txt")); err != nil {
			t.Errorf("renamed file missing: %v", err)
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "Groceries.txt")); !os.IsNotExist(err) {
			t.Errorf("old file still exists: %v", err)
		}
	})

	t.Run("max requires if-match", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"max":150000}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("max update", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"max":150000}`,
			map[string]string{"If-Match": created.Etag})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		detail := decode[budgetDetail](t, rec)
		if detail.Max != 150000 {
			t.Errorf("max = %d, want 150000", detail.Max)
		}
		if detail.Etag == created.Etag {
			t.Error("etag did not change after max update")
		}

		data, err := os.ReadFile(filepath.Join(ts.dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if !strings.HasPrefix(string(data), "max: 1500.00\n") {
			t.Errorf("file = %q, want updated max header", data)
		}
	})

	t.Run("stale max", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"max":150000}`,
			map[string]string{"If-Match": "sha256:deadbeef"})
		assertError(t, rec, http.StatusConflict, codeStale)
	})

	t.Run("combined rename and max", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries",
			`{"newName":"Food","max":200000}`, map[string]string{"If-Match": created.Etag})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		detail := decode[budgetDetail](t, rec)
		if detail.Name != "Food" || detail.Max != 200000 {
			t.Errorf("detail = %+v, want Food/200000", detail.Summary)
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "Food.txt")); err != nil {
			t.Errorf("renamed file missing: %v", err)
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "Groceries.txt")); !os.IsNotExist(err) {
			t.Errorf("old file still exists: %v", err)
		}
	})

	t.Run("currency cannot change", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"currency":"CLP"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("read-only max rejected but rename works", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\n\nnot an entry\n")
		loaded := ts.load("Broken")

		rec := ts.request(http.MethodPatch, "/api/budgets/Broken", `{"max":20000}`,
			map[string]string{"If-Match": loaded.Etag})
		assertError(t, rec, http.StatusConflict, codeReadOnly)

		rec = ts.request(http.MethodPatch, "/api/budgets/Broken", `{"newName":"Fixed"}`, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("rename status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "Fixed.txt")); err != nil {
			t.Errorf("renamed read-only file missing: %v", err)
		}
	})

	t.Run("rename conflict", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)
		ts.createBudget("Food", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"newName":"food"}`, nil)
		assertError(t, rec, http.StatusConflict, codeConflict)
	})

	t.Run("case-only rename", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"newName":"groceries"}`, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if detail := decode[budgetDetail](t, rec); detail.Name != "groceries" {
			t.Errorf("name = %q, want groceries", detail.Name)
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "groceries.txt")); err != nil {
			t.Errorf("case-renamed file missing: %v", err)
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries", `{"nickname":"x"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("missing budget", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPatch, "/api/budgets/Nope", `{}`, nil)
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}

func TestArchiveBudget(t *testing.T) {
	t.Parallel()

	t.Run("archive and list omission", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodDelete, "/api/budgets/Groceries", "", nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204 (body %q)", rec.Code, rec.Body.String())
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "archive", "Groceries.txt")); err != nil {
			t.Errorf("archived file missing: %v", err)
		}

		listRec := ts.request(http.MethodGet, "/api/budgets", "", nil)
		if got := strings.TrimSpace(listRec.Body.String()); got != "[]" {
			t.Errorf("list = %q, want empty array", got)
		}
	})

	t.Run("collision suffix", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 10000, budget.USD)
		if rec := ts.request(http.MethodDelete, "/api/budgets/Groceries", "", nil); rec.Code != http.StatusNoContent {
			t.Fatalf("first archive status = %d", rec.Code)
		}

		ts.createBudget("Groceries", 10000, budget.USD)
		if rec := ts.request(http.MethodDelete, "/api/budgets/Groceries", "", nil); rec.Code != http.StatusNoContent {
			t.Fatalf("second archive status = %d", rec.Code)
		}

		if _, err := os.Stat(filepath.Join(ts.dir, "archive", "Groceries-2.txt")); err != nil {
			t.Errorf("collision archive missing: %v", err)
		}
	})

	t.Run("read-only archive succeeds", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: nope\ncurrency: USD\n\nnot an entry\n")

		rec := ts.request(http.MethodDelete, "/api/budgets/Broken", "", nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204 (body %q)", rec.Code, rec.Body.String())
		}
		if _, err := os.Stat(filepath.Join(ts.dir, "archive", "Broken.txt")); err != nil {
			t.Errorf("archived read-only file missing: %v", err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodDelete, "/api/budgets/Nope", "", nil)
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}
