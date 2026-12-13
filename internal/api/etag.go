package api

import (
	"fmt"
	"net/http"
	"strings"
)

// parseIfMatch extracts the strong entity tag from an If-Match header. The
// server emits unquoted tags ("sha256:…") in JSON, so both the bare form and
// the HTTP-quoted form are accepted. Weak tags, lists, and "*" are rejected
// because mutations require an exact strong validator.
func parseIfMatch(header string) (string, error) {
	raw := strings.TrimSpace(header)
	if raw == "" {
		return "", fmt.Errorf("If-Match header is required")
	}
	if raw == "*" {
		return "", fmt.Errorf("If-Match must name a specific entity tag")
	}
	if strings.Contains(raw, ",") {
		return "", fmt.Errorf("If-Match must contain a single entity tag")
	}
	if strings.HasPrefix(raw, "W/") {
		return "", fmt.Errorf("weak If-Match entity tags are not supported")
	}

	if strings.HasPrefix(raw, `"`) {
		if len(raw) < 2 || !strings.HasSuffix(raw, `"`) {
			return "", fmt.Errorf("malformed If-Match entity tag")
		}
		raw = raw[1 : len(raw)-1]
		if strings.Contains(raw, `"`) {
			return "", fmt.Errorf("malformed If-Match entity tag")
		}
	} else if strings.Contains(raw, `"`) {
		return "", fmt.Errorf("malformed If-Match entity tag")
	}

	if raw == "" {
		return "", fmt.Errorf("If-Match entity tag is empty")
	}
	return raw, nil
}

// requireIfMatch reads and validates the request's If-Match header.
func requireIfMatch(r *http.Request) (string, error) {
	return parseIfMatch(r.Header.Get("If-Match"))
}

// setETag exposes the current content validator on a response.
func setETag(w http.ResponseWriter, etag string) {
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
}
