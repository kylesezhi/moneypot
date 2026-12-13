package api

import (
	"net/http"
	"strings"
	"testing"

	"moneypot/internal/budget"
)

func TestAddEntry(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 125000, budget.USD)

		rec := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-09", -14500, "Linen rentals"),
			map[string]string{"If-Match": created.Etag})
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %q)", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Location"); got != "/api/budgets/Groceries/entries" {
			t.Errorf("Location = %q", got)
		}

		detail := decode[budgetDetail](t, rec)
		if len(detail.Entries) != 1 {
			t.Fatalf("got %d entries, want 1", len(detail.Entries))
		}
		entry := detail.Entries[0]
		if entry.Index != 0 || entry.Date != "2026-12-09" || entry.Amount != -14500 || entry.Note != "Linen rentals" {
			t.Errorf("entry = %+v", entry)
		}
		if detail.Etag == created.Etag {
			t.Error("etag did not change after add")
		}
		if detail.Etag != rec.Header().Get("ETag") {
			t.Errorf("ETag header %q != detail etag %q", rec.Header().Get("ETag"), detail.Etag)
		}
		if detail.Spent != 14500 || detail.Remaining != 110500 {
			t.Errorf("totals = %+v", detail.Summary.Totals)
		}

		loaded := ts.load("Groceries")
		if len(loaded.Entries) != 1 || loaded.Entries[0].Amount != -14500 {
			t.Errorf("stored entries = %+v", loaded.Entries)
		}
	})

	t.Run("same-date stable ordering", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 100000, budget.USD)

		first := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-12", -100, "First"),
			map[string]string{"If-Match": created.Etag})
		if first.Code != http.StatusCreated {
			t.Fatalf("first add status = %d (body %q)", first.Code, first.Body.String())
		}
		afterFirst := decode[budgetDetail](t, first)

		second := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-12", -200, "Second"),
			map[string]string{"If-Match": afterFirst.Etag})
		if second.Code != http.StatusCreated {
			t.Fatalf("second add status = %d (body %q)", second.Code, second.Body.String())
		}
		detail := decode[budgetDetail](t, second)
		if len(detail.Entries) != 2 {
			t.Fatalf("got %d entries, want 2", len(detail.Entries))
		}
		if detail.Entries[0].Note != "First" || detail.Entries[1].Note != "Second" {
			t.Errorf("same-date order = %q,%q, want First,Second",
				detail.Entries[0].Note, detail.Entries[1].Note)
		}
		if detail.Entries[0].Index != 0 || detail.Entries[1].Index != 1 {
			t.Errorf("indexes = %d,%d, want 0,1", detail.Entries[0].Index, detail.Entries[1].Index)
		}
	})

	t.Run("stale etag", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 100000, budget.USD)
		ts.addEntry("Groceries", created.Etag, "2026-12-01", -100, "Existing")
		current := ts.load("Groceries")

		rec := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-02", -200, "Stale"),
			map[string]string{"If-Match": created.Etag})
		assertError(t, rec, http.StatusConflict, codeStale)

		loaded := ts.load("Groceries")
		if len(loaded.Entries) != 1 || loaded.Etag != current.Etag {
			t.Errorf("file changed after stale rejection: %+v", loaded.Entries)
		}
	})

	t.Run("read-only", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\n\nnot an entry\n")
		loaded := ts.load("Broken")

		rec := ts.request(http.MethodPost, "/api/budgets/Broken/entries",
			validEntryBody("2026-12-01", -100, "Nope"),
			map[string]string{"If-Match": loaded.Etag})
		assertError(t, rec, http.StatusConflict, codeReadOnly)
	})

	t.Run("invalid fields", func(t *testing.T) {
		cases := []struct {
			name string
			body string
		}{
			{"invalid date", validEntryBody("2026-02-30", -100, "Bad date")},
			{"zero amount", validEntryBody("2026-12-01", 0, "Zero")},
			{"long note", validEntryBody("2026-12-01", -100, strings.Repeat("x", 501))},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ts := newTestServer(t, nil)
				created := ts.createBudget("Groceries", 100000, budget.USD)

				rec := ts.request(http.MethodPost, "/api/budgets/Groceries/entries", tc.body,
					map[string]string{"If-Match": created.Etag})
				assertError(t, rec, http.StatusBadRequest, codeInvalid)

				if loaded := ts.load("Groceries"); len(loaded.Entries) != 0 {
					t.Errorf("entries changed after rejected add: %+v", loaded.Entries)
				}
			})
		}
	})

	t.Run("missing if-match", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.createBudget("Groceries", 100000, budget.USD)

		rec := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-01", -100, "No etag"), nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("missing budget", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets/Nope/entries",
			validEntryBody("2026-12-01", -100, "Nope"),
			map[string]string{"If-Match": "sha256:whatever"})
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}

func TestPatchEntry(t *testing.T) {
	t.Parallel()

	// setup creates one budget with one entry and returns the current etag.
	setup := func(t *testing.T) (*testServer, string) {
		t.Helper()
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 100000, budget.USD)
		ts.addEntry("Groceries", created.Etag, "2026-12-01", -14500, "Original")
		return ts, ts.load("Groceries").Etag
	}

	cases := []struct {
		name  string
		body  string
		check func(t *testing.T, entry budget.Entry)
	}{
		{
			name: "date only",
			body: `{"date":"2026-12-20"}`,
			check: func(t *testing.T, e budget.Entry) {
				if e.Date != "2026-12-20" || e.Amount != -14500 || e.Note != "Original" {
					t.Errorf("entry = %+v", e)
				}
			},
		},
		{
			name: "amount only",
			body: `{"amount":-9999}`,
			check: func(t *testing.T, e budget.Entry) {
				if e.Amount != -9999 || e.Date != "2026-12-01" || e.Note != "Original" {
					t.Errorf("entry = %+v", e)
				}
			},
		},
		{
			name: "note only preserves amount sign",
			body: `{"note":"Updated"}`,
			check: func(t *testing.T, e budget.Entry) {
				if e.Note != "Updated" || e.Amount != -14500 {
					t.Errorf("entry = %+v", e)
				}
			},
		},
		{
			name: "combined",
			body: `{"date":"2026-12-25","amount":-500,"note":"All new"}`,
			check: func(t *testing.T, e budget.Entry) {
				if e.Date != "2026-12-25" || e.Amount != -500 || e.Note != "All new" {
					t.Errorf("entry = %+v", e)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts, etag := setup(t)

			rec := ts.request(http.MethodPatch, "/api/budgets/Groceries/entries/0", tc.body,
				map[string]string{"If-Match": etag})
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
			}
			detail := decode[budgetDetail](t, rec)
			if len(detail.Entries) != 1 {
				t.Fatalf("got %d entries, want 1", len(detail.Entries))
			}
			tc.check(t, detail.Entries[0])
		})
	}

	t.Run("stale", func(t *testing.T) {
		ts, _ := setup(t)
		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries/entries/0", `{"note":"Stale"}`,
			map[string]string{"If-Match": "sha256:deadbeef"})
		assertError(t, rec, http.StatusConflict, codeStale)
	})

	t.Run("read-only", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\n\nnot an entry\n")
		loaded := ts.load("Broken")

		rec := ts.request(http.MethodPatch, "/api/budgets/Broken/entries/0", `{"note":"Nope"}`,
			map[string]string{"If-Match": loaded.Etag})
		assertError(t, rec, http.StatusConflict, codeReadOnly)
	})

	t.Run("invalid index", func(t *testing.T) {
		for _, index := range []string{"99", "abc", "-1"} {
			t.Run(index, func(t *testing.T) {
				ts, etag := setup(t)
				rec := ts.request(http.MethodPatch, "/api/budgets/Groceries/entries/"+index,
					`{"note":"Nope"}`, map[string]string{"If-Match": etag})
				assertError(t, rec, http.StatusNotFound, codeNotFound)
			})
		}
	})

	t.Run("malformed JSON", func(t *testing.T) {
		ts, etag := setup(t)
		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries/entries/0", `{`,
			map[string]string{"If-Match": etag})
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("missing if-match", func(t *testing.T) {
		ts, _ := setup(t)
		rec := ts.request(http.MethodPatch, "/api/budgets/Groceries/entries/0", `{"note":"x"}`, nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("missing budget", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPatch, "/api/budgets/Nope/entries/0", `{"note":"x"}`,
			map[string]string{"If-Match": "sha256:whatever"})
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}

func TestDeleteEntry(t *testing.T) {
	t.Parallel()

	setup := func(t *testing.T) *testServer {
		t.Helper()
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 100000, budget.USD)
		first := ts.addEntry("Groceries", created.Etag, "2026-12-01", -100, "First")
		ts.addEntry("Groceries", first.Etag, "2026-12-02", -200, "Second")
		return ts
	}

	t.Run("success", func(t *testing.T) {
		ts := setup(t)
		loaded := ts.load("Groceries")

		rec := ts.request(http.MethodDelete, "/api/budgets/Groceries/entries/0", "",
			map[string]string{"If-Match": loaded.Etag})
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204 (body %q)", rec.Code, rec.Body.String())
		}
		if rec.Body.Len() != 0 {
			t.Errorf("204 body = %q, want empty", rec.Body.String())
		}
		if rec.Header().Get("ETag") == "" {
			t.Error("ETag header is empty")
		}

		after := ts.load("Groceries")
		if len(after.Entries) != 1 || after.Entries[0].Note != "Second" {
			t.Errorf("entries after delete = %+v", after.Entries)
		}
	})

	t.Run("stale", func(t *testing.T) {
		ts := setup(t)
		rec := ts.request(http.MethodDelete, "/api/budgets/Groceries/entries/0", "",
			map[string]string{"If-Match": "sha256:deadbeef"})
		assertError(t, rec, http.StatusConflict, codeStale)
		if loaded := ts.load("Groceries"); len(loaded.Entries) != 2 {
			t.Errorf("entries changed after stale rejection: %+v", loaded.Entries)
		}
	})

	t.Run("read-only", func(t *testing.T) {
		ts := newTestServer(t, nil)
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\n\nnot an entry\n")
		loaded := ts.load("Broken")

		rec := ts.request(http.MethodDelete, "/api/budgets/Broken/entries/0", "",
			map[string]string{"If-Match": loaded.Etag})
		assertError(t, rec, http.StatusConflict, codeReadOnly)
	})

	t.Run("invalid index", func(t *testing.T) {
		for _, index := range []string{"99", "abc", "-1"} {
			t.Run(index, func(t *testing.T) {
				ts := setup(t)
				loaded := ts.load("Groceries")
				rec := ts.request(http.MethodDelete, "/api/budgets/Groceries/entries/"+index, "",
					map[string]string{"If-Match": loaded.Etag})
				assertError(t, rec, http.StatusNotFound, codeNotFound)
			})
		}
	})

	t.Run("missing if-match", func(t *testing.T) {
		ts := setup(t)
		rec := ts.request(http.MethodDelete, "/api/budgets/Groceries/entries/0", "", nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})

	t.Run("missing budget", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodDelete, "/api/budgets/Nope/entries/0", "",
			map[string]string{"If-Match": "sha256:whatever"})
		assertError(t, rec, http.StatusNotFound, codeNotFound)
	})
}
