package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moneypot/internal/budget"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("usd", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		created, err := s.Create(" Groceries ", 125000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		wantContent := "max: 1250.00\ncurrency: USD\n\n"
		if created.Name != "Groceries" {
			t.Errorf("Name = %q, want %q", created.Name, "Groceries")
		}
		if created.Max != 125000 {
			t.Errorf("Max = %d, want 125000", created.Max)
		}
		if created.Currency != budget.USD {
			t.Errorf("Currency = %q, want %q", created.Currency, budget.USD)
		}
		if len(created.Entries) != 0 {
			t.Errorf("Entries = %+v, want none", created.Entries)
		}
		if created.ReadOnly() {
			t.Error("new budget reported as read-only")
		}
		if created.UpdatedAt.IsZero() {
			t.Error("UpdatedAt is zero")
		}
		if want := testEtag([]byte(wantContent)); created.Etag != want {
			t.Errorf("Etag = %q, want %q", created.Etag, want)
		}

		path := filepath.Join(dir, "Groceries.txt")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read created file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}

		loaded, err := s.Load("groceries")
		if err != nil {
			t.Fatalf("Load created budget: %v", err)
		}
		if loaded.Etag != created.Etag {
			t.Errorf("loaded etag = %q, want %q", loaded.Etag, created.Etag)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read dir: %v", err)
		}
		if len(entries) != 1 {
			t.Errorf("data dir has %d entries, want 1", len(entries))
		}
	})

	t.Run("clp with extension", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		created, err := s.Create("Car.txt", 600000, budget.CLP)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if created.Name != "Car" {
			t.Errorf("Name = %q, want %q", created.Name, "Car")
		}

		wantContent := "max: 600000\ncurrency: CLP\n\n"
		data, err := os.ReadFile(filepath.Join(dir, "Car.txt"))
		if err != nil {
			t.Fatalf("read created file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}
	})

	t.Run("duplicate name in any case", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		if _, err := s.Create("Groceries", 100000, budget.USD); err != nil {
			t.Fatalf("Create: %v", err)
		}
		path := filepath.Join(dir, "Groceries.txt")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read original: %v", err)
		}

		for _, duplicate := range []string{"GROCERIES", "groceries.txt", "GrOcErIeS.TXT"} {
			if _, err := s.Create(duplicate, 999, budget.USD); !errors.Is(err, ErrAlreadyExists) {
				t.Errorf("Create(%q) error = %v, want ErrAlreadyExists", duplicate, err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read original after duplicate: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Errorf("duplicate Create(%q) changed the original file", duplicate)
			}
		}
	})

	t.Run("invalid input creates no file", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		// max is an exact minor-unit int64, so fractional/over-precision values
		// cannot reach this layer; they are rejected when the API decodes JSON.
		cases := []struct {
			name     string
			max      int64
			currency budget.Currency
		}{
			{name: "", max: 100, currency: budget.USD},
			{name: " . ", max: 100, currency: budget.USD},
			{name: ".hidden", max: 100, currency: budget.USD},
			{name: "a/b", max: 100, currency: budget.USD},
			{name: strings.Repeat("a", 101), max: 100, currency: budget.USD},
			{name: "Zero", max: 0, currency: budget.USD},
			{name: "Negative", max: -1, currency: budget.USD},
			{name: "BadCurrency", max: 100, currency: "EUR"},
			{name: "LowerCurrency", max: 100, currency: "usd"},
			{name: "EmptyCurrency", max: 100, currency: ""},
		}
		for _, tc := range cases {
			if _, err := s.Create(tc.name, tc.max, tc.currency); !errors.Is(err, ErrInvalid) {
				t.Errorf("Create(%q, %d, %q) error = %v, want ErrInvalid", tc.name, tc.max, tc.currency, err)
			}
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read dir: %v", err)
		}
		if len(entries) != 0 {
			t.Errorf("invalid creates left %d files behind: %v", len(entries), entries)
		}
	})
}
