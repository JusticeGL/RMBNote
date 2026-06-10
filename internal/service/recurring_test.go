package service

import (
	"testing"

	"moneynote/internal/model"
)

func TestAdvanceAndFirstRun(t *testing.T) {
	if got := advance(model.RecurringDaily, "2026-01-31"); got != "2026-02-01" {
		t.Errorf("daily advance=%s", got)
	}
	if got := advance(model.RecurringWeekly, "2026-01-01"); got != "2026-01-08" {
		t.Errorf("weekly advance=%s", got)
	}
	if got := advance(model.RecurringMonthly, "2026-01-15"); got != "2026-02-15" {
		t.Errorf("monthly advance=%s", got)
	}

	// Monthly first run: day already passed this month -> next month.
	r := &model.Recurring{Freq: model.RecurringMonthly, DayOfMonth: 5}
	if got := firstRun(r, "2026-01-10"); got != "2026-02-05" {
		t.Errorf("firstRun past day=%s want 2026-02-05", got)
	}
	// Day still ahead this month -> this month.
	if got := firstRun(r, "2026-01-03"); got != "2026-01-05" {
		t.Errorf("firstRun future day=%s want 2026-01-05", got)
	}
}

func TestRunDueRecurringCatchUp(t *testing.T) {
	gdb := newTestDB(t)
	a := mustAccount(t, gdb, "工资卡", model.AccountBank, base, 0)

	tpl := RecurringTemplate{Type: model.TxnIncome, Amount: 100000, AccountID: a.ID}
	r := &model.Recurring{Name: "工资", Freq: model.RecurringMonthly, DayOfMonth: 1, Enabled: true}
	if _, err := CreateRecurring(gdb, r, tpl, "2026-01-01"); err != nil {
		t.Fatal(err)
	}

	// By 2026-03-15 three monthly incomes (Jan/Feb/Mar) are due.
	n, err := RunDueRecurring(gdb, base, "2026-03-15")
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("generated %d want 3", n)
	}
	if got := balance(t, gdb, a.ID); got != 300000 {
		t.Fatalf("balance=%d want 300000", got)
	}

	// Running again the same day generates nothing.
	n, err = RunDueRecurring(gdb, base, "2026-03-15")
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("second run generated %d want 0", n)
	}
}

func TestMonthsBetween(t *testing.T) {
	got := monthsBetween("2026-01", "2026-04")
	want := []string{"2026-01", "2026-02", "2026-03", "2026-04"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("months[%d]=%s want %s", i, got[i], want[i])
		}
	}
}
