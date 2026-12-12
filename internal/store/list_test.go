package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"moneypot/internal/budget"
)

const (
	groceriesFile = "max: 1250.00\ncurrency: USD\n\n" +
		"2026-12-09  -145.00  Linen rentals\n" +
		"2026-12-10  -210.00  Bakery cake\n"
	coffeeFile = "max: 10000\ncurrency: CLP\n\n" +
		"2026-12-11  -11200  Beans\n"
	brokenFile = "max: 100.00\ncurrency: USD\n\n" +
		"2026-12-11  -1.00  Ok\n" +
		"2026-02-30  -1.00  Bad date\n" +
		"not an entry\n"
	emptyFile = "max: 600.00\ncurrency: USD\n"
)

func TestList(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	base := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	fixtures := []struct {
		name    string
		content string
		mtime   time.Time
	}{
		{name: "Groceries", content: groceriesFile, mtime: base.Add(time.Hour)},
		{name: "Coffee", content: coffeeFile, mtime: base.Add(4 * time.Hour)},
		{name: "Broken", content: brokenFile, mtime: base.Add(3 * time.Hour)},
		{name: "Empty", content: emptyFile, mtime: base},
	}

	for _, fixture := range fixtures {
		path := filepath.Join(dir, fixture.name+txtExt)
		if err := os.WriteFile(path, []byte(fixture.content), 0o644); err != nil {
			t.Fatalf("write %q: %v", fixture.name, err)
		}
		if err := os.Chtimes(path, fixture.mtime, fixture.mtime); err != nil {
			t.Fatalf("chtimes %q: %v", fixture.name, err)
		}
	}

	// Files and directories that must not appear in the listing.
	ignored := map[string]string{
		".hidden.txt":     groceriesFile,
		"notes.md":        groceriesFile,
		"nested/Deep.txt": groceriesFile,
		"archive/Old.txt": groceriesFile,
	}
	for name, content := range ignored {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %q: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write ignored %q: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "Folder.txt"), 0o755); err != nil {
		t.Fatalf("mkdir Folder.txt: %v", err)
	}

	list, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	gotNames := make([]string, len(list))
	for i, summary := range list {
		gotNames[i] = summary.Name
	}
	wantNames := []string{"Coffee", "Broken", "Groceries", "Empty"}
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("names = %v, want %v", gotNames, wantNames)
	}

	type wantSummary struct {
		max        int64
		currency   budget.Currency
		exponent   int
		spent      int64
		remaining  int64
		percent    int64
		overBudget bool
		entryCount int
		warnings   int
		readOnly   bool
		mtime      time.Time
		content    string
	}
	want := map[string]wantSummary{
		"Groceries": {
			max: 125000, currency: budget.USD, exponent: 2,
			spent: 35500, remaining: 89500, percent: 28,
			entryCount: 2, content: groceriesFile, mtime: base.Add(time.Hour),
		},
		"Coffee": {
			max: 10000, currency: budget.CLP, exponent: 0,
			spent: 11200, remaining: -1200, percent: 112, overBudget: true,
			entryCount: 1, content: coffeeFile, mtime: base.Add(4 * time.Hour),
		},
		"Broken": {
			max: 10000, currency: budget.USD, exponent: 2,
			spent: 100, remaining: 9900, percent: 1,
			entryCount: 1, warnings: 2, readOnly: true,
			content: brokenFile, mtime: base.Add(3 * time.Hour),
		},
		"Empty": {
			max: 60000, currency: budget.USD, exponent: 2,
			remaining: 60000, content: emptyFile, mtime: base,
		},
	}

	for _, summary := range list {
		want := want[summary.Name]
		if summary.Max != want.max {
			t.Errorf("%s: Max = %d, want %d", summary.Name, summary.Max, want.max)
		}
		if summary.Currency != want.currency {
			t.Errorf("%s: Currency = %q, want %q", summary.Name, summary.Currency, want.currency)
		}
		if summary.CurrencyExponent != want.exponent {
			t.Errorf("%s: CurrencyExponent = %d, want %d", summary.Name, summary.CurrencyExponent, want.exponent)
		}
		if summary.Spent != want.spent {
			t.Errorf("%s: Spent = %d, want %d", summary.Name, summary.Spent, want.spent)
		}
		if summary.Remaining != want.remaining {
			t.Errorf("%s: Remaining = %d, want %d", summary.Name, summary.Remaining, want.remaining)
		}
		if summary.PercentUsed != want.percent {
			t.Errorf("%s: PercentUsed = %d, want %d", summary.Name, summary.PercentUsed, want.percent)
		}
		if summary.OverBudget != want.overBudget {
			t.Errorf("%s: OverBudget = %v, want %v", summary.Name, summary.OverBudget, want.overBudget)
		}
		if summary.EntryCount != want.entryCount {
			t.Errorf("%s: EntryCount = %d, want %d", summary.Name, summary.EntryCount, want.entryCount)
		}
		if len(summary.Warnings) != want.warnings {
			t.Errorf("%s: warning count = %d, want %d", summary.Name, len(summary.Warnings), want.warnings)
		}
		if summary.ReadOnly != want.readOnly {
			t.Errorf("%s: ReadOnly = %v, want %v", summary.Name, summary.ReadOnly, want.readOnly)
		}
		if summary.UpdatedAt.Unix() != want.mtime.Unix() {
			t.Errorf("%s: UpdatedAt = %v, want %v", summary.Name, summary.UpdatedAt, want.mtime)
		}
		if got, want := summary.Etag, testEtag([]byte(want.content)); got != want {
			t.Errorf("%s: Etag = %q, want %q", summary.Name, got, want)
		}
	}
}

func TestListEmpty(t *testing.T) {
	t.Parallel()

	s, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	list, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list == nil {
		t.Fatal("List returned nil, want an empty slice")
	}
	if len(list) != 0 {
		t.Fatalf("List returned %d summaries, want 0", len(list))
	}
}
