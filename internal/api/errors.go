package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"moneypot/internal/store"
)

// Stable API error codes. Clients may switch on these; messages are for humans.
const (
	codeInvalid  = "invalid"
	codeNotFound = "not_found"
	codeConflict = "conflict"
	codeStale    = "stale"
	codeReadOnly = "read_only"
	codeTooLarge = "too_large"
	codeInternal = "internal"
)

// apiError is the body of the error envelope.
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// errorEnvelope wraps every API error: {"error":{"code","message","details?"}}.
type errorEnvelope struct {
	Error apiError `json:"error"`
}

// writeJSON writes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeAPIError writes the standard error envelope.
func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{Error: apiError{Code: code, Message: message}})
}

// storeErrorMapping is the HTTP status and stable error code for a store error.
type storeErrorMapping struct {
	status int
	code   string
}

// mapStoreError translates the store's sentinel errors into status/code pairs.
// Unknown errors become an opaque internal error.
func mapStoreError(err error) storeErrorMapping {
	switch {
	case errors.Is(err, store.ErrInvalid):
		return storeErrorMapping{http.StatusBadRequest, codeInvalid}
	case errors.Is(err, store.ErrNotFound):
		return storeErrorMapping{http.StatusNotFound, codeNotFound}
	case errors.Is(err, store.ErrAlreadyExists):
		return storeErrorMapping{http.StatusConflict, codeConflict}
	case errors.Is(err, store.ErrAmbiguous):
		return storeErrorMapping{http.StatusConflict, codeConflict}
	case errors.Is(err, store.ErrStale):
		return storeErrorMapping{http.StatusConflict, codeStale}
	case errors.Is(err, store.ErrReadOnly):
		return storeErrorMapping{http.StatusConflict, codeReadOnly}
	case errors.Is(err, store.ErrTooLarge):
		return storeErrorMapping{http.StatusRequestEntityTooLarge, codeTooLarge}
	default:
		return storeErrorMapping{http.StatusInternalServerError, codeInternal}
	}
}

// writeStoreError maps a store error to the API envelope. Internal errors are
// logged and their details withheld from the client.
func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	mapping := mapStoreError(err)
	if mapping.code == codeInternal {
		s.logger.Error("request failed", "error", err)
		writeAPIError(w, mapping.status, mapping.code, "internal server error")
		return
	}
	writeAPIError(w, mapping.status, mapping.code, err.Error())
}

// decodeBody reads a single JSON object from the request body into dst.
// Unknown fields are rejected. When allowEmpty is true an empty body is treated
// as an empty object, which supports PATCH requests that change nothing.
func decodeBody(r *http.Request, dst any, allowEmpty bool) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		if allowEmpty {
			return nil
		}
		return errors.New("request body is required")
	}
	if data[0] != '{' {
		return errors.New("request body must be a JSON object")
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

// writeDecodeError reports request decoding failures. Oversized bodies are
// distinguished from malformed JSON because http.MaxBytesReader surfaces a
// typed error only once the handler reads the body.
func writeDecodeError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		writeAPIError(w, http.StatusRequestEntityTooLarge, codeTooLarge,
			fmt.Sprintf("request body exceeds %d bytes", maxBodyBytes))
		return
	}
	writeAPIError(w, http.StatusBadRequest, codeInvalid, "invalid request body: "+err.Error())
}
