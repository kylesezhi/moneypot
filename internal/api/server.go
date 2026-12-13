// Package api exposes the budget store over a JSON HTTP API and serves the
// embedded single-page app for non-API routes.
package api

import (
	"io/fs"
	"log/slog"
	"net/http"

	"moneypot/internal/store"
)

// maxBodyBytes is the largest request body the API accepts. Mutating requests
// are tiny JSON documents; anything larger is rejected with too_large.
const maxBodyBytes = 64 << 10 // 64 KiB

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	store  *store.Store
	webFS  fs.FS
	logger *slog.Logger
}

// New builds the full HTTP handler: the JSON API, the health endpoint, and the
// SPA fallback. webFS is the built frontend rooted at its dist directory; it may
// be nil for API-only use. A nil logger falls back to slog.Default.
func New(st *store.Store, webFS fs.FS, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	s := &Server{store: st, webFS: webFS, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)

	mux.HandleFunc("GET /api/budgets", s.handleListBudgets)
	mux.HandleFunc("POST /api/budgets", s.handleCreateBudget)
	mux.HandleFunc("GET /api/budgets/{name}", s.handleGetBudget)
	mux.HandleFunc("PATCH /api/budgets/{name}", s.handlePatchBudget)
	mux.HandleFunc("DELETE /api/budgets/{name}", s.handleArchiveBudget)
	mux.HandleFunc("POST /api/budgets/{name}/entries", s.handleAddEntry)
	mux.HandleFunc("PATCH /api/budgets/{name}/entries/{index}", s.handlePatchEntry)
	mux.HandleFunc("DELETE /api/budgets/{name}/entries/{index}", s.handleDeleteEntry)

	// Unknown API paths must never fall through to the SPA.
	mux.HandleFunc("/api", s.handleAPINotFound)
	mux.HandleFunc("/api/", s.handleAPINotFound)
	mux.HandleFunc("/", s.handleSPA)

	// Middleware runs outermost first: security headers, panic recovery,
	// request logging, then the body limit closest to the handlers.
	var h http.Handler = mux
	h = s.limitBody(h)
	h = s.logRequests(h)
	h = s.recoverPanics(h)
	h = s.securityHeaders(h)
	return h
}

// handleHealthz reports liveness for the container healthcheck subcommand.
func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAPINotFound returns the JSON error envelope for unknown API paths so
// clients never receive the SPA HTML from an API URL.
func (s *Server) handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	writeAPIError(w, http.StatusNotFound, codeNotFound, "API endpoint not found")
}
