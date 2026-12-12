package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"moneypot/internal/budget"
)

// List summarises every immediate budget file in the data directory, newest
// first by modification time. Dotfiles, directories (including archive/),
// non-.txt files, and nested files are ignored. Each file is parsed fully, so
// malformed budgets appear with their warnings and ReadOnly set.
//
// Ties in modification time keep directory order, which is lexical by filename.
func (s *Store) List() ([]budget.Summary, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("list data directory %q: %w", s.dir, err)
	}

	summaries := make([]budget.Summary, 0, len(entries))
	for _, entry := range entries {
		name, ok := budgetFileBase(entry)
		if !ok {
			continue
		}

		summary, ok, err := s.summaryFor(filepath.Join(s.dir, entry.Name()), name)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		summaries = append(summaries, summary)
	}

	sort.SliceStable(summaries, func(i, j int) bool {
		return summaries[i].UpdatedAt.After(summaries[j].UpdatedAt)
	})

	return summaries, nil
}

// summaryFor reads and parses one budget file. It reports ok=false when the
// file vanished or is no longer a regular file, which can happen while a
// concurrent rename or archive is in flight.
func (s *Store) summaryFor(path, name string) (budget.Summary, bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return budget.Summary{}, false, nil
	}
	if err != nil {
		return budget.Summary{}, false, fmt.Errorf("stat budget %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return budget.Summary{}, false, nil
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return budget.Summary{}, false, nil
	}
	if err != nil {
		return budget.Summary{}, false, fmt.Errorf("read budget %q: %w", path, err)
	}

	parsed, err := budget.Parse(bytes.NewReader(data), name)
	if err != nil {
		return budget.Summary{}, false, fmt.Errorf("parse budget %q: %w", path, err)
	}

	return budget.Summary{
		Name:             name,
		Max:              parsed.Max,
		Currency:         parsed.Currency,
		CurrencyExponent: parsed.Currency.Exponent(),
		Totals:           parsed.Totals(),
		EntryCount:       len(parsed.Entries),
		UpdatedAt:        info.ModTime(),
		ReadOnly:         parsed.ReadOnly(),
		Warnings:         parsed.Warnings,
		Etag:             etag(data),
	}, true, nil
}
