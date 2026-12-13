package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsExposed(t *testing.T) {
	t.Parallel()

	cases := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:8002", false},
		{"localhost:8002", false},
		{"[::1]:8002", false},
		{"0.0.0.0:8002", true},
		{":8002", true},
		{"[::]:8002", true},
		{"192.168.1.10:8002", true},
		{"example.com:8002", true},
		{"not-an-address", true},
	}

	for _, tc := range cases {
		if got, _ := isExposed(tc.addr); got != tc.want {
			t.Errorf("isExposed(%q) = %v, want %v", tc.addr, got, tc.want)
		}
	}
}

func TestHealthcheckTarget(t *testing.T) {
	cases := []struct {
		name   string
		url    string
		listen string
		want   string
	}{
		{"default", "", "", defaultHealthURL},
		{"listen port", "", "127.0.0.1:9123", "http://127.0.0.1:9123/healthz"},
		{"container bind", "", "0.0.0.0:8002", "http://127.0.0.1:8002/healthz"},
		{"explicit url wins", "http://example.test/healthz", "0.0.0.0:9000", "http://example.test/healthz"},
		{"bad listen", "", "nonsense", defaultHealthURL},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HEALTHCHECK_URL", tc.url)
			t.Setenv("LISTEN_ADDR", tc.listen)
			if got := healthcheckTarget(); got != tc.want {
				t.Errorf("healthcheckTarget() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunHealthcheck(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		}))
		defer server.Close()
		t.Setenv("HEALTHCHECK_URL", server.URL)

		if code := runHealthcheck(); code != 0 {
			t.Errorf("runHealthcheck() = %d, want 0", code)
		}
	})

	t.Run("unhealthy", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()
		t.Setenv("HEALTHCHECK_URL", server.URL)

		if code := runHealthcheck(); code != 1 {
			t.Errorf("runHealthcheck() = %d, want 1", code)
		}
	})
}
