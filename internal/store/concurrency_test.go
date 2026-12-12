package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"moneypot/internal/budget"
)

func TestConcurrent(t *testing.T) {
	t.Parallel()

	const n = 8

	t.Run("creates of the same name", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		start := make(chan struct{})
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				_, errs[i] = s.Create("Shared", int64(100000+i), budget.USD)
			}(i)
		}
		close(start)
		wg.Wait()

		success := 0
		for i, err := range errs {
			switch {
			case err == nil:
				success++
			case errors.Is(err, ErrAlreadyExists):
			default:
				t.Errorf("create %d error = %v, want nil or ErrAlreadyExists", i, err)
			}
		}
		if success != 1 {
			t.Fatalf("successful creates = %d, want 1", success)
		}

		loaded, err := s.Load("Shared")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if loaded.ReadOnly() {
			t.Error("created budget is read-only")
		}
		assertNoTempFiles(t, dir)
	})

	t.Run("adds with the same etag", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Shared", 1000000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		start := make(chan struct{})
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				_, errs[i] = s.AddEntry("Shared", created.Etag, "2026-12-12", -100, fmt.Sprintf("Add %d", i))
			}(i)
		}
		close(start)
		wg.Wait()

		success, stale := 0, 0
		for i, err := range errs {
			switch {
			case err == nil:
				success++
			case errors.Is(err, ErrStale):
				stale++
			default:
				t.Errorf("add %d error = %v, want nil or ErrStale", i, err)
			}
		}
		if success != 1 || stale != n-1 {
			t.Fatalf("success = %d, stale = %d, want 1 and %d", success, stale, n-1)
		}

		loaded, err := s.Load("Shared")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if len(loaded.Entries) != 1 {
			t.Errorf("entry count = %d, want 1", len(loaded.Entries))
		}
		assertNoTempFiles(t, dir)
	})

	t.Run("adds with refreshed etags", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := s.Create("Shared", 1000000, budget.USD); err != nil {
			t.Fatalf("Create: %v", err)
		}

		start := make(chan struct{})
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				note := fmt.Sprintf("Entry %d", i)
				for attempt := 0; attempt < 1000; attempt++ {
					current, err := s.Load("Shared")
					if err != nil {
						errs[i] = err
						return
					}
					_, err = s.AddEntry("Shared", current.Etag, "2026-12-12", int64(-100-i), note)
					if err == nil {
						return
					}
					if !errors.Is(err, ErrStale) {
						errs[i] = err
						return
					}
				}
				errs[i] = fmt.Errorf("add %d did not succeed after retries", i)
			}(i)
		}
		close(start)
		wg.Wait()

		for i, err := range errs {
			if err != nil {
				t.Errorf("add %d error = %v", i, err)
			}
		}

		loaded, err := s.Load("Shared")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if len(loaded.Entries) != n {
			t.Fatalf("entry count = %d, want %d", len(loaded.Entries), n)
		}
		notes := make([]string, len(loaded.Entries))
		for i, entry := range loaded.Entries {
			notes[i] = entry.Note
		}
		slices.Sort(notes)
		want := make([]string, n)
		for i := 0; i < n; i++ {
			want[i] = fmt.Sprintf("Entry %d", i)
		}
		if !slices.Equal(notes, want) {
			t.Errorf("notes = %v, want %v", notes, want)
		}
		assertNoTempFiles(t, dir)
	})

	t.Run("renames and archives", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		oldNames := make([]string, n)
		newNames := make([]string, n)
		for i := 0; i < n; i++ {
			oldNames[i] = fmt.Sprintf("Budget-%d", i)
			newNames[i] = fmt.Sprintf("Renamed-%d", i)
			created, err := s.Create(oldNames[i], 100000, budget.USD)
			if err != nil {
				t.Fatalf("Create %q: %v", oldNames[i], err)
			}
			if _, err := s.AddEntry(oldNames[i], created.Etag, "2026-12-12", -100, "Entry"); err != nil {
				t.Fatalf("AddEntry %q: %v", oldNames[i], err)
			}
		}

		start := make(chan struct{})
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				_, errs[i] = s.Update(oldNames[i], "", ptr(newNames[i]), nil)
			}(i)
		}
		close(start)
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Errorf("rename %d error = %v", i, err)
			}
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List after renames: %v", err)
		}
		listNames := summaryNames(list)
		slices.Sort(listNames)
		wantNames := slices.Clone(newNames)
		slices.Sort(wantNames)
		if !slices.Equal(listNames, wantNames) {
			t.Fatalf("names after renames = %v, want %v", listNames, wantNames)
		}
		for _, name := range newNames {
			loaded, err := s.Load(name)
			if err != nil {
				t.Fatalf("Load %q: %v", name, err)
			}
			if loaded.ReadOnly() {
				t.Errorf("renamed budget %q is read-only", name)
			}
		}

		start = make(chan struct{})
		errs = make([]error, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				errs[i] = s.Archive(newNames[i])
			}(i)
		}
		close(start)
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Errorf("archive %d error = %v", i, err)
			}
		}

		list, err = s.List()
		if err != nil {
			t.Fatalf("List after archives: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("budgets still listed after archives: %+v", list)
		}

		archiveDir := filepath.Join(dir, "archive")
		entries, err := os.ReadDir(archiveDir)
		if err != nil {
			t.Fatalf("read archive dir: %v", err)
		}
		if len(entries) != n {
			t.Errorf("archived file count = %d, want %d", len(entries), n)
		}
		for _, entry := range entries {
			f, err := os.Open(filepath.Join(archiveDir, entry.Name()))
			if err != nil {
				t.Fatalf("open archived file %q: %v", entry.Name(), err)
			}
			parsed, err := budget.Parse(f, entry.Name())
			f.Close()
			if err != nil {
				t.Fatalf("parse archived file %q: %v", entry.Name(), err)
			}
			if parsed.ReadOnly() {
				t.Errorf("archived file %q is malformed", entry.Name())
			}
		}
		assertNoTempFiles(t, dir)
		assertNoTempFiles(t, archiveDir)
	})
}
