package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"moneypot/internal/budget"
	"moneypot/internal/store"
)

// budgetDetail is the full budget representation returned by detail and
// mutation endpoints. Summary supplies name, limit, totals, counts, warnings,
// etag, and read-only state; entries are included only here.
type budgetDetail struct {
	budget.Summary
	Entries []budget.Entry `json:"entries"`
}

// detailFromBudget builds the API detail shape and normalises nil slices so
// JSON always contains arrays instead of null.
func detailFromBudget(b budget.Budget) budgetDetail {
	entries := b.Entries
	if entries == nil {
		entries = []budget.Entry{}
	}
	warnings := b.Warnings
	if warnings == nil {
		warnings = []budget.Warning{}
	}

	return budgetDetail{
		Summary: budget.Summary{
			Name:             b.Name,
			Max:              b.Max,
			Currency:         b.Currency,
			CurrencyExponent: b.Currency.Exponent(),
			Totals:           b.Totals(),
			EntryCount:       len(entries),
			UpdatedAt:        b.UpdatedAt,
			ReadOnly:         b.ReadOnly(),
			Warnings:         warnings,
			Etag:             b.Etag,
		},
		Entries: entries,
	}
}

// handleListBudgets returns budget summaries sorted newest mtime first.
func (s *Server) handleListBudgets(w http.ResponseWriter, r *http.Request) {
	summaries, err := s.store.List()
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	for i := range summaries {
		if summaries[i].Warnings == nil {
			summaries[i].Warnings = []budget.Warning{}
		}
	}
	writeJSON(w, http.StatusOK, summaries)
}

// createBudgetRequest is the POST /api/budgets body. max is in minor units.
type createBudgetRequest struct {
	Name     string          `json:"name"`
	Max      int64           `json:"max"`
	Currency budget.Currency `json:"currency"`
}

// handleCreateBudget creates a budget file and returns its detail.
func (s *Server) handleCreateBudget(w http.ResponseWriter, r *http.Request) {
	var req createBudgetRequest
	if err := decodeBody(r, &req, false); err != nil {
		writeDecodeError(w, err)
		return
	}

	created, err := s.store.Create(req.Name, req.Max, req.Currency)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, created.Etag)
	w.Header().Set("Location", "/api/budgets/"+url.PathEscape(created.Name))
	writeJSON(w, http.StatusCreated, detailFromBudget(created))
}

// handleGetBudget returns one budget with entries, warnings, and its etag.
func (s *Server) handleGetBudget(w http.ResponseWriter, r *http.Request) {
	loaded, err := s.store.Load(r.PathValue("name"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, loaded.Etag)
	writeJSON(w, http.StatusOK, detailFromBudget(loaded))
}

// patchBudgetRequest is the PATCH /api/budgets/{name} body. Currency is decoded
// only so it can be rejected explicitly; budgets lock their currency at create.
type patchBudgetRequest struct {
	NewName  *string         `json:"newName"`
	Max      *int64          `json:"max"`
	Currency json.RawMessage `json:"currency"`
}

// handlePatchBudget renames a budget, changes its max, or does both. Only a max
// change rewrites content, so only it requires a matching If-Match.
func (s *Server) handlePatchBudget(w http.ResponseWriter, r *http.Request) {
	var req patchBudgetRequest
	if err := decodeBody(r, &req, true); err != nil {
		writeDecodeError(w, err)
		return
	}
	if req.Currency != nil {
		writeAPIError(w, http.StatusBadRequest, codeInvalid, "currency cannot be changed")
		return
	}

	ifMatch := ""
	if req.Max != nil {
		var err error
		ifMatch, err = requireIfMatch(r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, codeInvalid, err.Error())
			return
		}
	}

	updated, err := s.store.Update(r.PathValue("name"), ifMatch, req.NewName, req.Max)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, updated.Etag)
	writeJSON(w, http.StatusOK, detailFromBudget(updated))
}

// handleArchiveBudget moves a budget into archive/ and returns no content.
func (s *Server) handleArchiveBudget(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Archive(r.PathValue("name")); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// createEntryRequest is the POST .../entries body. amount is signed minor units.
type createEntryRequest struct {
	Date   string `json:"date"`
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// handleAddEntry appends an entry and returns the updated budget detail.
func (s *Server) handleAddEntry(w http.ResponseWriter, r *http.Request) {
	ifMatch, err := requireIfMatch(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, codeInvalid, err.Error())
		return
	}

	var req createEntryRequest
	if err := decodeBody(r, &req, false); err != nil {
		writeDecodeError(w, err)
		return
	}

	updated, err := s.store.AddEntry(r.PathValue("name"), ifMatch, req.Date, req.Amount, req.Note)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, updated.Etag)
	w.Header().Set("Location", fmt.Sprintf("/api/budgets/%s/entries", url.PathEscape(updated.Name)))
	writeJSON(w, http.StatusCreated, detailFromBudget(updated))
}

// patchEntryRequest is the PATCH .../entries/{index} body. Nil fields are kept.
type patchEntryRequest struct {
	Date   *string `json:"date"`
	Amount *int64  `json:"amount"`
	Note   *string `json:"note"`
}

// handlePatchEntry edits an entry by its file-order index.
func (s *Server) handlePatchEntry(w http.ResponseWriter, r *http.Request) {
	ifMatch, err := requireIfMatch(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, codeInvalid, err.Error())
		return
	}

	index, err := parseEntryIndex(r)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, codeNotFound, err.Error())
		return
	}

	var req patchEntryRequest
	if err := decodeBody(r, &req, true); err != nil {
		writeDecodeError(w, err)
		return
	}

	updated, err := s.store.UpdateEntry(r.PathValue("name"), ifMatch, index, store.EntryPatch{
		Date:   req.Date,
		Amount: req.Amount,
		Note:   req.Note,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, updated.Etag)
	writeJSON(w, http.StatusOK, detailFromBudget(updated))
}

// handleDeleteEntry deletes an entry by its file-order index.
func (s *Server) handleDeleteEntry(w http.ResponseWriter, r *http.Request) {
	ifMatch, err := requireIfMatch(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, codeInvalid, err.Error())
		return
	}

	index, err := parseEntryIndex(r)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, codeNotFound, err.Error())
		return
	}

	updated, err := s.store.DeleteEntry(r.PathValue("name"), ifMatch, index)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	setETag(w, updated.Etag)
	w.WriteHeader(http.StatusNoContent)
}

// parseEntryIndex reads a non-negative file-order index from the path.
func parseEntryIndex(r *http.Request) (int, error) {
	raw := r.PathValue("index")
	index, err := strconv.Atoi(raw)
	if err != nil || index < 0 {
		return 0, fmt.Errorf("invalid entry index %q", raw)
	}
	return index, nil
}
