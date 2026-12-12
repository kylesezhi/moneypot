package budget

import "time"

// Entry is one ledger row. Index is the entry's position in the parsed file
// (date ascending, stable for equal dates) and is the value mutations use.
type Entry struct {
	Index  int    `json:"index"`
	Date   string `json:"date"`
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// Warning describes a line that could not be parsed or a header problem.
// Any warning makes the budget read-only for content writes.
type Warning struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Budget is a parsed budget file. UpdatedAt comes from the file mtime and Etag
// is the content-hash validator for the bytes on disk.
type Budget struct {
	Name      string    `json:"name"`
	Max       int64     `json:"max"`
	Currency  Currency  `json:"currency"`
	Entries   []Entry   `json:"entries"`
	Warnings  []Warning `json:"warnings"`
	UpdatedAt time.Time `json:"updatedAt"`
	Etag      string    `json:"etag"`
}

// ReadOnly reports whether the budget has parse warnings or header errors.
// Read-only budgets still allow rename and archive, but not content writes.
func (b Budget) ReadOnly() bool {
	return len(b.Warnings) > 0
}

// Totals are the derived money figures for a budget.
type Totals struct {
	Spent       int64 `json:"spent"`
	Remaining   int64 `json:"remaining"`
	PercentUsed int64 `json:"percentUsed"`
	OverBudget  bool  `json:"overBudget"`
}

// Summary is the API-facing list representation of a budget.
type Summary struct {
	Name             string   `json:"name"`
	Max              int64    `json:"max"`
	Currency         Currency `json:"currency"`
	CurrencyExponent int      `json:"currencyExponent"`
	Totals
	EntryCount int       `json:"entryCount"`
	UpdatedAt  time.Time `json:"updatedAt"`
	ReadOnly   bool      `json:"readOnly"`
	Warnings   []Warning `json:"warnings"`
	Etag       string    `json:"etag"`
}
