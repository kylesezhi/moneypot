package api

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moneypot/internal/budget"
	"moneypot/internal/store"
)

// testServer bundles a store, its HTTP handler, and captured logs.
type testServer struct {
	t       *testing.T
	store   *store.Store
	handler http.Handler
	dir     string
	logs    *bytes.Buffer
}

func newTestServer(t *testing.T, webFS fs.FS) *testServer {
	t.Helper()

	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("store.New(%q): %v", dir, err)
	}

	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(logs, nil))
	return &testServer{
		t:       t,
		store:   st,
		handler: New(st, webFS, logger),
		dir:     dir,
		logs:    logs,
	}
}

// request performs one request against the server. body may be empty.
func (ts *testServer) request(method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	ts.t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)
	return rec
}

// createBudget creates a budget through the store and returns it.
func (ts *testServer) createBudget(name string, max int64, currency budget.Currency) budget.Budget {
	ts.t.Helper()

	created, err := ts.store.Create(name, max, currency)
	if err != nil {
		ts.t.Fatalf("store.Create(%q): %v", name, err)
	}
	return created
}

// addEntry adds an entry through the store and returns the updated budget.
func (ts *testServer) addEntry(name, ifMatch, date string, amount int64, note string) budget.Budget {
	ts.t.Helper()

	updated, err := ts.store.AddEntry(name, ifMatch, date, amount, note)
	if err != nil {
		ts.t.Fatalf("store.AddEntry(%q): %v", name, err)
	}
	return updated
}

// load reads a budget through the store.
func (ts *testServer) load(name string) budget.Budget {
	ts.t.Helper()

	loaded, err := ts.store.Load(name)
	if err != nil {
		ts.t.Fatalf("store.Load(%q): %v", name, err)
	}
	return loaded
}

// writeRaw writes a budget file exactly as given, bypassing validation.
func (ts *testServer) writeRaw(name, content string) {
	ts.t.Helper()

	if err := os.WriteFile(filepath.Join(ts.dir, name+".txt"), []byte(content), 0o644); err != nil {
		ts.t.Fatalf("write raw budget %q: %v", name, err)
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var value T
	if err := json.NewDecoder(rec.Body).Decode(&value); err != nil {
		t.Fatalf("decode response body %q: %v", rec.Body.String(), err)
	}
	return value
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "application/json") {
		t.Errorf("Content-Type = %q, want JSON", got)
	}

	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error envelope %q: %v", rec.Body.String(), err)
	}
	if env.Error.Code != code {
		t.Errorf("error code = %q, want %q (body %q)", env.Error.Code, code, rec.Body.String())
	}
	if env.Error.Message == "" {
		t.Error("error message is empty")
	}
}

// validEntryBody builds a create-entry request body.
func validEntryBody(date string, amount int64, note string) string {
	payload := struct {
		Date   string `json:"date"`
		Amount int64  `json:"amount"`
		Note   string `json:"note"`
	}{date, amount, note}
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(data)
}
