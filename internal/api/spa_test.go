package api

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPA(t *testing.T) {
	t.Parallel()

	const indexHTML = "<!doctype html><html><body>Moneypot SPA</body></html>"
	webFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(indexHTML)},
		"assets/app-abc123.js": &fstest.MapFile{
			Data: []byte("console.log('moneypot')"),
		},
		"manifest.webmanifest": &fstest.MapFile{
			Data: []byte(`{"name":"Moneypot"}`),
		},
		"icons/icon-192.png": &fstest.MapFile{Data: []byte("png")},
	}

	t.Run("root serves index with no-cache", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		rec := ts.request(http.MethodGet, "/", "", nil)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if rec.Body.String() != indexHTML {
			t.Errorf("body = %q, want index HTML", rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("Cache-Control = %q, want no-cache", got)
		}
		if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
			t.Errorf("Content-Type = %q, want text/html", got)
		}
	})

	t.Run("deep links fall back to index", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		for _, target := range []string{"/b/Groceries", "/new", "/b/Groceries/edit", "/does-not-exist"} {
			t.Run(target, func(t *testing.T) {
				rec := ts.request(http.MethodGet, target, "", nil)
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
				}
				if rec.Body.String() != indexHTML {
					t.Errorf("body = %q, want index HTML", rec.Body.String())
				}
			})
		}
	})

	t.Run("hashed asset is immutable", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		rec := ts.request(http.MethodGet, "/assets/app-abc123.js", "", nil)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Errorf("Cache-Control = %q, want immutable", got)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Errorf("Content-Type = %q, want javascript", rec.Header().Get("Content-Type"))
		}
	})

	t.Run("missing asset is 404 and not SPA", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		rec := ts.request(http.MethodGet, "/assets/missing.js", "", nil)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "Moneypot SPA") {
			t.Error("missing asset returned the SPA HTML")
		}
	})

	t.Run("manifest is served", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		rec := ts.request(http.MethodGet, "/manifest.webmanifest", "", nil)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Moneypot") {
			t.Errorf("body = %q", rec.Body.String())
		}
	})

	t.Run("unknown API path is JSON 404", func(t *testing.T) {
		ts := newTestServer(t, webFS)
		rec := ts.request(http.MethodGet, "/api/unknown", "", nil)
		assertError(t, rec, http.StatusNotFound, codeNotFound)
		if strings.Contains(rec.Body.String(), "Moneypot SPA") {
			t.Error("unknown API path returned the SPA HTML")
		}
	})

	t.Run("nil web FS", func(t *testing.T) {
		ts := newTestServer(t, nil)
		rec := ts.request(http.MethodGet, "/", "", nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
