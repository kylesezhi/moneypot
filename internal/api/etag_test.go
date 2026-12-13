package api

import (
	"net/http"
	"strings"
	"testing"

	"moneypot/internal/budget"
)

func TestIfMatch(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		header  string
		want    string
		wantErr bool
	}{
		{"missing", "", "", true},
		{"bare", "sha256:abc", "sha256:abc", false},
		{"quoted", `"sha256:abc"`, "sha256:abc", false},
		{"weak", `W/"sha256:abc"`, "", true},
		{"list", "sha256:abc, sha256:def", "", true},
		{"wildcard", "*", "", true},
		{"unterminated quote", `"sha256:abc`, "", true},
		{"empty quoted", `""`, "", true},
		{"embedded quote", `sha"256:abc`, "", true},
		{"surrounding whitespace", "  sha256:abc  ", "sha256:abc", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseIfMatch(tc.header)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseIfMatch(%q) = %q, want error", tc.header, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseIfMatch(%q) error: %v", tc.header, err)
			}
			if got != tc.want {
				t.Errorf("parseIfMatch(%q) = %q, want %q", tc.header, got, tc.want)
			}
		})
	}

	t.Run("quoted tag accepted by an endpoint", func(t *testing.T) {
		ts := newTestServer(t, nil)
		created := ts.createBudget("Groceries", 10000, budget.USD)

		rec := ts.request(http.MethodPost, "/api/budgets/Groceries/entries",
			validEntryBody("2026-12-01", -100, "Quoted etag"),
			map[string]string{"If-Match": `"` + created.Etag + `"`})
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %q)", rec.Code, rec.Body.String())
		}
	})
}

// TestErrorMatrix exercises every endpoint against the stable status/code pairs.
func TestErrorMatrix(t *testing.T) {
	t.Parallel()

	type matrixCase struct {
		name    string
		method  string
		target  string
		body    string
		prepare func(*testing.T, *testServer) map[string]string
		status  int
		code    string
	}

	create := func(ts *testServer) {
		ts.createBudget("Groceries", 100000, budget.USD)
	}
	createWithEntry := func(ts *testServer) {
		create(ts)
		created := ts.load("Groceries")
		ts.addEntry("Groceries", created.Etag, "2026-12-01", -100, "Entry")
	}
	readOnly := func(ts *testServer) {
		ts.writeRaw("Broken", "max: 100.00\ncurrency: USD\n\nnot an entry\n")
	}

	cases := []matrixCase{
		{
			name: "list/create endpoint invalid body", method: http.MethodPost, target: "/api/budgets",
			body: `{`, status: http.StatusBadRequest, code: codeInvalid,
		},
		{
			name: "create conflict", method: http.MethodPost, target: "/api/budgets",
			body: `{"name":"groceries","max":100,"currency":"USD"}`,
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				create(ts)
				return nil
			},
			status: http.StatusConflict, code: codeConflict,
		},
		{
			name: "create invalid", method: http.MethodPost, target: "/api/budgets",
			body:   `{"name":"Euros","max":100,"currency":"EUR"}`,
			status: http.StatusBadRequest, code: codeInvalid,
		},
		{
			name: "create too large", method: http.MethodPost, target: "/api/budgets",
			body:   `{"name":"` + strings.Repeat("x", maxBodyBytes+1) + `","max":1,"currency":"USD"}`,
			status: http.StatusRequestEntityTooLarge, code: codeTooLarge,
		},
		{
			name: "get not found", method: http.MethodGet, target: "/api/budgets/Missing",
			status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "patch not found", method: http.MethodPatch, target: "/api/budgets/Missing",
			body: `{}`, status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "patch stale", method: http.MethodPatch, target: "/api/budgets/Groceries",
			body: `{"max":200000}`,
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				create(ts)
				return map[string]string{"If-Match": "sha256:deadbeef"}
			},
			status: http.StatusConflict, code: codeStale,
		},
		{
			name: "patch read-only", method: http.MethodPatch, target: "/api/budgets/Broken",
			body: `{"max":200000}`,
			prepare: func(t *testing.T, ts *testServer) map[string]string {
				readOnly(ts)
				return map[string]string{"If-Match": ts.load("Broken").Etag}
			},
			status: http.StatusConflict, code: codeReadOnly,
		},
		{
			name: "patch rename conflict", method: http.MethodPatch, target: "/api/budgets/Groceries",
			body: `{"newName":"food"}`,
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				create(ts)
				ts.createBudget("Food", 1000, budget.USD)
				return nil
			},
			status: http.StatusConflict, code: codeConflict,
		},
		{
			name: "archive not found", method: http.MethodDelete, target: "/api/budgets/Missing",
			status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "add entry not found", method: http.MethodPost, target: "/api/budgets/Missing/entries",
			body: validEntryBody("2026-12-01", -100, "x"),
			prepare: func(_ *testing.T, _ *testServer) map[string]string {
				return map[string]string{"If-Match": "sha256:whatever"}
			},
			status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "add entry stale", method: http.MethodPost, target: "/api/budgets/Groceries/entries",
			body: validEntryBody("2026-12-01", -100, "x"),
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				create(ts)
				return map[string]string{"If-Match": "sha256:deadbeef"}
			},
			status: http.StatusConflict, code: codeStale,
		},
		{
			name: "add entry read-only", method: http.MethodPost, target: "/api/budgets/Broken/entries",
			body: validEntryBody("2026-12-01", -100, "x"),
			prepare: func(t *testing.T, ts *testServer) map[string]string {
				readOnly(ts)
				return map[string]string{"If-Match": ts.load("Broken").Etag}
			},
			status: http.StatusConflict, code: codeReadOnly,
		},
		{
			name: "add entry invalid", method: http.MethodPost, target: "/api/budgets/Groceries/entries",
			body: validEntryBody("2026-02-30", -100, "x"),
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				create(ts)
				return map[string]string{"If-Match": ts.load("Groceries").Etag}
			},
			status: http.StatusBadRequest, code: codeInvalid,
		},
		{
			name: "patch entry bad index", method: http.MethodPatch, target: "/api/budgets/Groceries/entries/99",
			body: `{"note":"x"}`,
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				createWithEntry(ts)
				return map[string]string{"If-Match": ts.load("Groceries").Etag}
			},
			status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "patch entry stale", method: http.MethodPatch, target: "/api/budgets/Groceries/entries/0",
			body: `{"note":"x"}`,
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				createWithEntry(ts)
				return map[string]string{"If-Match": "sha256:deadbeef"}
			},
			status: http.StatusConflict, code: codeStale,
		},
		{
			name: "patch entry read-only", method: http.MethodPatch, target: "/api/budgets/Broken/entries/0",
			body: `{"note":"x"}`,
			prepare: func(t *testing.T, ts *testServer) map[string]string {
				readOnly(ts)
				return map[string]string{"If-Match": ts.load("Broken").Etag}
			},
			status: http.StatusConflict, code: codeReadOnly,
		},
		{
			name: "delete entry bad index", method: http.MethodDelete, target: "/api/budgets/Groceries/entries/nope",
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				createWithEntry(ts)
				return map[string]string{"If-Match": ts.load("Groceries").Etag}
			},
			status: http.StatusNotFound, code: codeNotFound,
		},
		{
			name: "delete entry stale", method: http.MethodDelete, target: "/api/budgets/Groceries/entries/0",
			prepare: func(_ *testing.T, ts *testServer) map[string]string {
				createWithEntry(ts)
				return map[string]string{"If-Match": "sha256:deadbeef"}
			},
			status: http.StatusConflict, code: codeStale,
		},
		{
			name: "delete entry read-only", method: http.MethodDelete, target: "/api/budgets/Broken/entries/0",
			prepare: func(t *testing.T, ts *testServer) map[string]string {
				readOnly(ts)
				return map[string]string{"If-Match": ts.load("Broken").Etag}
			},
			status: http.StatusConflict, code: codeReadOnly,
		},
		{
			name: "unknown API path", method: http.MethodGet, target: "/api/does-not-exist",
			status: http.StatusNotFound, code: codeNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer(t, nil)
			headers := map[string]string(nil)
			if tc.prepare != nil {
				headers = tc.prepare(t, ts)
			}

			rec := ts.request(tc.method, tc.target, tc.body, headers)
			assertError(t, rec, tc.status, tc.code)
		})
	}
}
