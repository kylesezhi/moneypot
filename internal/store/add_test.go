package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"moneypot/internal/budget"
)

func TestAddEntry(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Groceries", 125000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		updated, err := s.AddEntry("groceries", created.Etag, "2026-12-09", -14500, "  Linen rentals  ")
		if err != nil {
			t.Fatalf("AddEntry: %v", err)
		}

		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"},
		}
		if !slices.Equal(updated.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, wantEntries)
		}
		if updated.Name != "Groceries" {
			t.Errorf("Name = %q, want %q", updated.Name, "Groceries")
		}
		if updated.ReadOnly() {
			t.Error("updated budget is read-only")
		}

		wantContent := "max: 1250.00\ncurrency: USD\n\n2026-12-09  -145.00  Linen rentals\n"
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
		}
		if updated.Etag == created.Etag {
			t.Error("etag did not change after adding an entry")
		}

		data, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}

		loaded, err := s.Load("Groceries")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if loaded.Etag != updated.Etag {
			t.Errorf("loaded etag = %q, want %q", loaded.Etag, updated.Etag)
		}
		if !slices.Equal(loaded.Entries, wantEntries) {
			t.Errorf("loaded entries = %+v, want %+v", loaded.Entries, wantEntries)
		}
	})

	t.Run("clp and credit", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Car", 600000, budget.CLP)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		updated, err := s.AddEntry("Car", created.Etag, "2026-12-10", 5000, "Deposit")
		if err != nil {
			t.Fatalf("AddEntry: %v", err)
		}
		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-10", Amount: 5000, Note: "Deposit"},
		}
		if !slices.Equal(updated.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, wantEntries)
		}

		wantContent := "max: 600000\ncurrency: CLP\n\n2026-12-10  5000  Deposit\n"
		data, err := os.ReadFile(filepath.Join(dir, "Car.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}
	})

	t.Run("same-date ordering is stable", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Equal", 100000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		etag := created.Etag
		adds := []struct {
			date   string
			amount int64
			note   string
		}{
			{date: "2026-12-12", amount: -300, note: "Third"},
			{date: "2026-12-10", amount: -100, note: "First"},
			{date: "2026-12-12", amount: -200, note: "Second"},
		}
		var updated budget.Budget
		for _, add := range adds {
			updated, err = s.AddEntry("Equal", etag, add.date, add.amount, add.note)
			if err != nil {
				t.Fatalf("AddEntry(%q, %q): %v", add.date, add.note, err)
			}
			etag = updated.Etag
		}

		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-10", Amount: -100, Note: "First"},
			{Index: 1, Date: "2026-12-12", Amount: -300, Note: "Third"},
			{Index: 2, Date: "2026-12-12", Amount: -200, Note: "Second"},
		}
		if !slices.Equal(updated.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, wantEntries)
		}
	})

	t.Run("invalid entries do not mutate", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Groceries", 125000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		path := filepath.Join(dir, "Groceries.txt")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read original: %v", err)
		}

		cases := []struct {
			name   string
			date   string
			amount int64
			note   string
		}{
			{name: "bad date", date: "2026-02-30", amount: -100},
			{name: "empty date", date: "", amount: -100},
			{name: "zero amount", date: "2026-12-09", amount: 0, note: "Zero"},
			{name: "long note", date: "2026-12-09", amount: -100, note: strings.Repeat("a", 501)},
			{name: "control character", date: "2026-12-09", amount: -100, note: "line\nbreak"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := s.AddEntry("Groceries", created.Etag, tc.date, tc.amount, tc.note)
				if !errors.Is(err, ErrInvalid) {
					t.Errorf("AddEntry error = %v, want ErrInvalid", err)
				}
				after, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read file after failure: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Errorf("failed add changed the file:\nbefore = %q\nafter  = %q", before, after)
				}
			})
		}
	})

	t.Run("stale etag", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Groceries", 125000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		external := "max: 1250.00\ncurrency: USD\n\n2026-12-11  -1.00  Hand edit\n"
		path := filepath.Join(dir, "Groceries.txt")
		if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
			t.Fatalf("external write: %v", err)
		}

		if _, err := s.AddEntry("Groceries", created.Etag, "2026-12-09", -100, "New"); !errors.Is(err, ErrStale) {
			t.Errorf("AddEntry error = %v, want ErrStale", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after stale: %v", err)
		}
		if string(after) != external {
			t.Errorf("stale add changed the file:\n got = %q\nwant = %q", after, external)
		}
	})

	t.Run("read-only budget", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		broken := "max: 100.00\ncurrency: USD\n\n2026-12-11  -1.00  Ok\nnot a valid line\n"
		path := filepath.Join(dir, "Broken.txt")
		if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
			t.Fatalf("write broken budget: %v", err)
		}
		loaded, err := s.Load("Broken")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !loaded.ReadOnly() {
			t.Fatal("fixture is not read-only")
		}

		if _, err := s.AddEntry("Broken", loaded.Etag, "2026-12-12", -200, "New"); !errors.Is(err, ErrReadOnly) {
			t.Errorf("AddEntry error = %v, want ErrReadOnly", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after rejection: %v", err)
		}
		if string(after) != broken {
			t.Errorf("read-only add changed the file:\n got = %q\nwant = %q", after, broken)
		}
	})
}
