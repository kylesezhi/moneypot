package api

import (
	"bytes"
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// handleSPA serves the embedded frontend. Existing files are served directly;
// unknown paths that look like assets return 404, while extensionless routes
// fall back to index.html so client-side deep links work on refresh.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if s.webFS == nil {
		http.NotFound(w, r)
		return
	}

	clean := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == "." {
		rel = "index.html"
	}

	if fs.ValidPath(rel) {
		if info, err := fs.Stat(s.webFS, rel); err == nil && !info.IsDir() {
			s.serveEmbedded(w, r, rel, info)
			return
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	// A missing hashed asset or manifest must not silently return HTML.
	if looksLikeAsset(clean) {
		http.NotFound(w, r)
		return
	}

	info, err := fs.Stat(s.webFS, "index.html")
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	s.serveEmbedded(w, r, "index.html", info)
}

// serveEmbedded writes one embedded file with appropriate caching and content
// type headers. Hashed assets are immutable; index.html is always revalidated.
func (s *Server) serveEmbedded(w http.ResponseWriter, r *http.Request, rel string, info fs.FileInfo) {
	data, err := fs.ReadFile(s.webFS, rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	name := path.Base(rel)
	contentType := mime.TypeByExtension(path.Ext(name))
	switch {
	case contentType != "":
	case path.Ext(name) == ".webmanifest":
		contentType = "application/manifest+json"
	default:
		contentType = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", contentType)

	switch {
	case strings.HasPrefix(rel, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case name == "index.html":
		w.Header().Set("Cache-Control", "no-cache")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}

	http.ServeContent(w, r, name, info.ModTime(), bytes.NewReader(data))
}

// looksLikeAsset reports whether a missing path should 404 instead of falling
// back to the SPA. Budget deep links never count as assets.
func looksLikeAsset(p string) bool {
	if strings.HasPrefix(p, "/b/") || p == "/" || p == "/index.html" {
		return false
	}
	if strings.HasPrefix(p, "/assets/") {
		return true
	}
	switch strings.ToLower(path.Ext(p)) {
	case ".js", ".css", ".map", ".png", ".jpg", ".jpeg", ".gif", ".svg",
		".ico", ".webp", ".woff", ".woff2", ".ttf", ".otf", ".webmanifest",
		".json", ".xml", ".txt":
		return true
	default:
		return false
	}
}
