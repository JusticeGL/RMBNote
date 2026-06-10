package service

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"moneynote/internal/db"
	"moneynote/internal/model"
)

const base = "CNY"

// newTestDB returns a migrated, empty SQLite database backed by a temp file.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Migrate(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return gdb
}

func mustAccount(t *testing.T, gdb *gorm.DB, name string, typ model.AccountType, ccy string, initial int64) *model.Account {
	t.Helper()
	a := &model.Account{Name: name, Type: typ, CurrencyCode: ccy, InitialBalance: initial, InNetWorth: true}
	if err := CreateAccount(gdb, a); err != nil {
		t.Fatalf("create account: %v", err)
	}
	return a
}

func balance(t *testing.T, gdb *gorm.DB, id uint) int64 {
	t.Helper()
	var a model.Account
	if err := gdb.First(&a, id).Error; err != nil {
		t.Fatalf("load account: %v", err)
	}
	return a.Balance
}

func TestMulDivRound(t *testing.T) {
	cases := []struct{ a, num, den, want int64 }{
		{10000, 7 * model.RateScale, model.RateScale, 70000}, // 100.00 * 7 = 700.00
		{1, 1, 2, 1},   // 0.5 rounds up
		{1, 1, 3, 0},   // 0.333 rounds down
		{-1, 1, 2, -1}, // symmetric rounding away from zero
		{0, 5, 3, 0},
		// a*num overflows int64 (7e19); the 128-bit path must still be exact.
		{100_000_000_000, 7 * model.RateScale, model.RateScale, 700_000_000_000},
		// Large negative amount keeps its sign through the wide multiply.
		{-100_000_000_000, 7 * model.RateScale, model.RateScale, -700_000_000_000},
		// Holding valuation: qty(1e6 * 1e8) * price(1e6) / 1e8 = 1e12.
		{100_000_000_000_000, 1_000_000, model.QuantityScale, 1_000_000_000_000},
	}
	for _, c := range cases {
		if got := mulDivRound(c.a, c.num, c.den); got != c.want {
			t.Errorf("mulDivRound(%d,%d,%d)=%d want %d", c.a, c.num, c.den, got, c.want)
		}
	}
}

func TestConvert(t *testing.T) {
	gdb := newTestDB(t)
	// USD = 7.00 CNY on 2026-01-01.
	if err := SetRate(gdb, "USD", "2026-01-01", 7*model.RateScale, "test"); err != nil {
		t.Fatal(err)
	}

	// Base currency converts 1:1 without needing a rate row.
	amt, rate, err := Convert(gdb, 12345, base, "2026-02-02", base)
	if err != nil || amt != 12345 || rate != model.RateScale {
		t.Fatalf("base convert: amt=%d rate=%d err=%v", amt, rate, err)
	}

	// 100.00 USD on a later date uses the most recent prior rate.
	amt, rate, err = Convert(gdb, 10000, "USD", "2026-03-01", base)
	if err != nil {
		t.Fatal(err)
	}
	if amt != 70000 || rate != 7*model.RateScale {
		t.Fatalf("usd convert: amt=%d rate=%d", amt, rate)
	}

	// A date before any known rate falls back to the earliest rate.
	if _, _, err := Convert(gdb, 10000, "USD", "2020-01-01", base); err != nil {
		t.Fatalf("fallback convert: %v", err)
	}

	// Unknown currency yields ErrNoRate.
	if _, _, err := Convert(gdb, 100, "JPY", "2026-01-01", base); err != ErrNoRate {
		t.Fatalf("want ErrNoRate, got %v", err)
	}
}

func TestTransactionBalances(t *testing.T) {
	gdb := newTestDB(t)
	a := mustAccount(t, gdb, "现金", model.AccountCash, base, 0)
	b := mustAccount(t, gdb, "银行", model.AccountBank, base, 0)

	// Expense reduces the account balance.
	exp, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnExpense, Amount: 5000, AccountID: a.ID, Date: "2026-01-10",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := balance(t, gdb, a.ID); got != -5000 {
		t.Fatalf("after expense balance=%d want -5000", got)
	}
	if exp.AmountBase != 5000 || exp.RateUsed != model.RateScale {
		t.Fatalf("base amount/rate wrong: %+v", exp)
	}

	// Income increases it.
	if _, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnIncome, Amount: 3000, AccountID: a.ID, Date: "2026-01-11",
	}); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, gdb, a.ID); got != -2000 {
		t.Fatalf("after income balance=%d want -2000", got)
	}

	// Transfer moves money between accounts.
	tr, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnTransfer, Amount: 1000, AccountID: a.ID,
		ToAccountID: &b.ID, ToAmount: 1000, Date: "2026-01-12",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := balance(t, gdb, a.ID); got != -3000 {
		t.Fatalf("after transfer from=%d want -3000", got)
	}
	if got := balance(t, gdb, b.ID); got != 1000 {
		t.Fatalf("after transfer to=%d want 1000", got)
	}

	// Updating the expense amount re-bases the balance correctly.
	if _, err := UpdateTransaction(gdb, base, exp.ID, &TxnInput{
		Type: model.TxnExpense, Amount: 8000, AccountID: a.ID, Date: "2026-01-10",
	}); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, gdb, a.ID); got != -6000 { // was -3000, +5000 reversed -8000 applied
		t.Fatalf("after update balance=%d want -6000", got)
	}

	// Deleting the transfer reverses both legs.
	if err := DeleteTransaction(gdb, tr.ID); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, gdb, a.ID); got != -5000 {
		t.Fatalf("after delete from=%d want -5000", got)
	}
	if got := balance(t, gdb, b.ID); got != 0 {
		t.Fatalf("after delete to=%d want 0", got)
	}
}

func TestTransactionRejectsBadDate(t *testing.T) {
	gdb := newTestDB(t)
	a := mustAccount(t, gdb, "现金", model.AccountCash, base, 0)
	for _, bad := range []string{"", "2026/01/10", "2026-1-10", "20260110", "not-a-date"} {
		_, err := CreateTransaction(gdb, base, &TxnInput{
			Type: model.TxnExpense, Amount: 100, AccountID: a.ID, Date: bad,
		})
		if err != ErrBadDate {
			t.Fatalf("date %q: want ErrBadDate, got %v", bad, err)
		}
	}
}

func TestUpdateAccountCurrencyLocked(t *testing.T) {
	gdb := newTestDB(t)

	// An untouched account may still change its currency.
	empty := mustAccount(t, gdb, "钱包", model.AccountCash, base, 0)
	if _, err := UpdateAccount(gdb, empty.ID, &model.Account{
		Name: empty.Name, Type: empty.Type, CurrencyCode: "USD",
	}); err != nil {
		t.Fatalf("currency change on empty account: %v", err)
	}

	// Once a transaction references the account, the currency is frozen.
	used := mustAccount(t, gdb, "现金", model.AccountCash, base, 0)
	if _, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnExpense, Amount: 100, AccountID: used.ID, Date: "2026-01-10",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateAccount(gdb, used.ID, &model.Account{
		Name: used.Name, Type: used.Type, CurrencyCode: "EUR",
	}); err != ErrCurrencyLocked {
		t.Fatalf("want ErrCurrencyLocked, got %v", err)
	}
	// A non-currency edit is still allowed on a referenced account.
	if _, err := UpdateAccount(gdb, used.ID, &model.Account{
		Name: "改名", Type: used.Type, CurrencyCode: base,
	}); err != nil {
		t.Fatalf("rename referenced account: %v", err)
	}
}

func TestCrossCurrencyTransactionBase(t *testing.T) {
	gdb := newTestDB(t)
	if err := SetRate(gdb, "USD", "2026-01-01", 7*model.RateScale, "test"); err != nil {
		t.Fatal(err)
	}
	usd := mustAccount(t, gdb, "美元户", model.AccountBank, "USD", 0)

	tx, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnExpense, Amount: 10000, AccountID: usd.ID, Date: "2026-02-01",
	})
	if err != nil {
		t.Fatal(err)
	}
	if tx.AmountBase != 70000 {
		t.Fatalf("amountBase=%d want 70000", tx.AmountBase)
	}
	// The account balance stays in its own currency.
	if got := balance(t, gdb, usd.ID); got != -10000 {
		t.Fatalf("usd balance=%d want -10000", got)
	}
}

func TestNetWorth(t *testing.T) {
	gdb := newTestDB(t)
	bank := mustAccount(t, gdb, "银行", model.AccountBank, base, 100000) // +1000.00 asset
	credit := mustAccount(t, gdb, "信用卡", model.AccountCredit, base, 0)
	inv := mustAccount(t, gdb, "证券", model.AccountInvestment, base, 0)

	// Spend on the credit card -> it becomes a liability of 200.00.
	if _, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnExpense, Amount: 20000, AccountID: credit.ID, Date: "2026-01-05",
	}); err != nil {
		t.Fatal(err)
	}
	// A holding worth 2 * 500.00 = 1000.00.
	if err := CreateHolding(gdb, &model.Holding{
		AccountID: inv.ID, AssetKind: model.AssetStock, Name: "测试股",
		Quantity: 2 * model.QuantityScale, CurrentPrice: 50000, CurrencyCode: base,
	}); err != nil {
		t.Fatal(err)
	}

	nw, err := ComputeNetWorth(gdb, base, "2026-01-10")
	if err != nil {
		t.Fatal(err)
	}
	if nw.TotalAssetsBase != 200000 { // bank 100000 + holding 100000
		t.Fatalf("assets=%d want 200000", nw.TotalAssetsBase)
	}
	if nw.TotalLiabilitiesBase != 20000 {
		t.Fatalf("liabilities=%d want 20000", nw.TotalLiabilitiesBase)
	}
	if nw.NetWorthBase != 180000 {
		t.Fatalf("networth=%d want 180000", nw.NetWorthBase)
	}
	_ = bank
}

func TestBudgetProgress(t *testing.T) {
	gdb := newTestDB(t)
	a := mustAccount(t, gdb, "现金", model.AccountCash, base, 0)
	cat := model.Category{Name: "餐饮", Kind: model.CategoryExpense}
	if err := gdb.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTransaction(gdb, base, &TxnInput{
		Type: model.TxnExpense, Amount: 12000, AccountID: a.ID,
		CategoryID: &cat.ID, Date: "2026-03-08",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := SetBudget(gdb, "2026-03", &cat.ID, 50000); err != nil {
		t.Fatal(err)
	}
	views, err := ListBudgets(gdb, "2026-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 1 {
		t.Fatalf("want 1 budget, got %d", len(views))
	}
	if views[0].Spent != 12000 || views[0].Remaining != 38000 {
		t.Fatalf("spent=%d remaining=%d", views[0].Spent, views[0].Remaining)
	}
}
