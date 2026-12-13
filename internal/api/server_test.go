package api

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"moneypot/internal/store"
)

func TestHealthz(t *testing.T) {
	t.Parallel()

	ts := newTestServer(t, nil)
	rec := ts.request(http.MethodGet, "/healthz", "", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "application/json") {
		t.Errorf("Content-Type = %q, want JSON", got)
	}

	body := decode[map[string]string](t, rec)
	if body["status"] != "ok" {
		t.Errorf("body = %v, want status ok", body)
	}
}

func TestErrorEnvelope(t *testing.T) {
	t.Parallel()

	s := &Server{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}

	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"invalid", fmt.Errorf("%w: bad name", store.ErrInvalid), http.StatusBadRequest, codeInvalid},
		{"not found", fmt.Errorf("%w: missing", store.ErrNotFound), http.StatusNotFound, codeNotFound},
		{"already exists", fmt.Errorf("%w: dup", store.ErrAlreadyExists), http.StatusConflict, codeConflict},
		{"ambiguous", fmt.Errorf("%w: dup", store.ErrAmbiguous), http.StatusConflict, codeConflict},
		{"stale", fmt.Errorf("%w: changed", store.ErrStale), http.StatusConflict, codeStale},
		{"read only", fmt.Errorf("%w: warnings", store.ErrReadOnly), http.StatusConflict, codeReadOnly},
		{"too large", fmt.Errorf("%w: 2MB", store.ErrTooLarge), http.StatusRequestEntityTooLarge, codeTooLarge},
		{"internal", errors.New("secret database detail"), http.StatusInternalServerError, codeInternal},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.writeStoreError(rec, tc.err)
			assertError(t, rec, tc.status, tc.code)

			if tc.code == codeInternal && strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("internal error leaked details: %q", rec.Body.String())
			}
		})
	}

	t.Run("malformed JSON", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodPost, "/api/budgets", "{not-json", nil)
		assertError(t, rec, http.StatusBadRequest, codeInvalid)
	})
}

func TestMiddleware(t *testing.T) {
	t.Parallel()

	t.Run("security headers", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodGet, "/healthz", "", nil)

		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("Referrer-Policy = %q, want no-referrer", got)
		}
		if got := rec.Header().Get("Content-Security-Policy"); got == "" {
			t.Error("Content-Security-Policy is empty")
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("X-Frame-Options = %q, want DENY", got)
		}
	})

	t.Run("body limit", func(t *testing.T) {
		ts := newTestServer(t, nil)
		body := `{"name":"` + strings.Repeat("x", maxBodyBytes+1024) + `","max":1,"currency":"USD"}`
		rec := ts.request(http.MethodPost, "/api/budgets", body, nil)
		assertError(t, rec, http.StatusRequestEntityTooLarge, codeTooLarge)
	})

	t.Run("panic recovery", func(t *testing.T) {
		logs := &strings.Builder{}
		s := &Server{logger: slog.New(slog.NewTextHandler(logs, nil))}

		handler := s.recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom")
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/explode", nil))

		assertError(t, rec, http.StatusInternalServerError, codeInternal)
		if !strings.Contains(logs.String(), "panic recovered") {
			t.Errorf("panic was not logged: %q", logs.String())
		}
	})

	t.Run("request logging", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodGet, "/healthz", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}

		logged := ts.logs.String()
		for _, want := range []string{"http request", "path=/healthz", "status=200"} {
			if !strings.Contains(logged, want) {
				t.Errorf("log output %q does not contain %q", logged, want)
			}
		}
	})
}
