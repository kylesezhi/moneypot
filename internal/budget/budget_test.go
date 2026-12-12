package budget

import "testing"

func TestBudgetReadOnly(t *testing.T) {
	t.Parallel()

	b := Budget{Name: "Groceries"}
	if b.ReadOnly() {
		t.Fatal("clean budget reported as read-only")
	}

	b.Warnings = append(b.Warnings, Warning{Line: 1, Message: "invalid date"})
	if !b.ReadOnly() {
		t.Fatal("budget with a warning reported as writable")
	}
}
