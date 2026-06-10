package service

import (
	"time"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// Overview is the dashboard summary: current net worth plus this month's flows.
type Overview struct {
	NetWorth     NetWorth `json:"netWorth"`
	Month        string   `json:"month"`
	MonthIncome  int64    `json:"monthIncome"`
	MonthExpense int64    `json:"monthExpense"`
}

// MonthFlow is one bucket of the income/expense trend.
type MonthFlow struct {
	Month   string `json:"month"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
}

// CategorySlice is one slice of a category breakdown.
type CategorySlice struct {
	CategoryID   *uint  `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Total        int64  `json:"total"`
}

// sumFlow returns the summed base-currency amount for a type within a range.
func sumFlow(db *gorm.DB, typ model.TxnType, from, to string) (int64, error) {
	var total *int64
	err := db.Model(&model.Transaction{}).
		Where("type = ? AND date >= ? AND date <= ?", typ, from, to).
		Select("SUM(amount_base)").Scan(&total).Error
	if err != nil || total == nil {
		return 0, err
	}
	return *total, nil
}

// GetOverview computes net worth and the current month's income/expense.
func GetOverview(db *gorm.DB, base, today string) (Overview, error) {
	nw, err := ComputeNetWorth(db, base, today)
	if err != nil {
		return Overview{}, err
	}
	month := today[:7]
	from := month + "-01"
	income, err := sumFlow(db, model.TxnIncome, from, today)
	if err != nil {
		return Overview{}, err
	}
	expense, err := sumFlow(db, model.TxnExpense, from, today)
	if err != nil {
		return Overview{}, err
	}
	return Overview{NetWorth: nw, Month: month, MonthIncome: income, MonthExpense: expense}, nil
}

// GetTrend returns monthly income/expense buckets for the inclusive [from,to]
// month range, filling empty months with zeros.
func GetTrend(db *gorm.DB, from, to string) ([]MonthFlow, error) {
	type row struct {
		Month string
		Type  string
		Total int64
	}
	var rows []row
	err := db.Model(&model.Transaction{}).
		Select("substr(date,1,7) AS month, type, SUM(amount_base) AS total").
		Where("type IN ? AND date >= ? AND date <= ?",
			[]string{string(model.TxnIncome), string(model.TxnExpense)}, from, to).
		Group("month, type").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	buckets := map[string]*MonthFlow{}
	for _, m := range monthsBetween(from[:7], to[:7]) {
		buckets[m] = &MonthFlow{Month: m}
	}
	for _, r := range rows {
		b, ok := buckets[r.Month]
		if !ok {
			b = &MonthFlow{Month: r.Month}
			buckets[r.Month] = b
		}
		if r.Type == string(model.TxnIncome) {
			b.Income = r.Total
		} else {
			b.Expense = r.Total
		}
	}
	out := make([]MonthFlow, 0, len(buckets))
	for _, m := range monthsBetween(from[:7], to[:7]) {
		out = append(out, *buckets[m])
	}
	return out, nil
}

// GetCategoryBreakdown sums base-currency amounts per category for a kind.
func GetCategoryBreakdown(db *gorm.DB, kind, from, to string) ([]CategorySlice, error) {
	typ := model.TxnExpense
	if kind == string(model.CategoryIncome) {
		typ = model.TxnIncome
	}
	type row struct {
		CategoryID *uint
		Total      int64
	}
	var rows []row
	err := db.Model(&model.Transaction{}).
		Select("category_id, SUM(amount_base) AS total").
		Where("type = ? AND date >= ? AND date <= ?", typ, from, to).
		Group("category_id").Order("total DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	names, err := categoryNames(db)
	if err != nil {
		return nil, err
	}
	out := make([]CategorySlice, 0, len(rows))
	for _, r := range rows {
		name := "未分类"
		if r.CategoryID != nil {
			if n, ok := names[*r.CategoryID]; ok {
				name = n
			}
		}
		out = append(out, CategorySlice{CategoryID: r.CategoryID, CategoryName: name, Total: r.Total})
	}
	return out, nil
}

func categoryNames(db *gorm.DB) (map[uint]string, error) {
	var cats []model.Category
	if err := db.Find(&cats).Error; err != nil {
		return nil, err
	}
	m := make(map[uint]string, len(cats))
	for _, c := range cats {
		m[c.ID] = c.Name
	}
	return m, nil
}

// monthsBetween returns the inclusive list of yyyy-mm strings from..to.
func monthsBetween(from, to string) []string {
	start, err1 := time.Parse("2006-01", from)
	end, err2 := time.Parse("2006-01", to)
	if err1 != nil || err2 != nil || end.Before(start) {
		return []string{from}
	}
	var months []string
	for d := start; !d.After(end); d = d.AddDate(0, 1, 0) {
		months = append(months, d.Format("2006-01"))
	}
	return months
}

// DefaultTrendRange returns the [from,to] dates covering the last n months,
// ending today.
func DefaultTrendRange(today string, n int) (string, string) {
	t, err := time.Parse("2006-01-02", today)
	if err != nil {
		return today, today
	}
	from := t.AddDate(0, -(n-1), 0).Format("2006-01") + "-01"
	return from, today
}
