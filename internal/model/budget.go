package model

// Budget caps spending for a month, optionally scoped to a single expense
// category. Amount is in base-currency minor units. A nil CategoryID means an
// overall monthly budget across all expense categories.
type Budget struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	CategoryID *uint  `gorm:"index:idx_budget_period,unique" json:"categoryId"`
	Period     string `gorm:"size:7;not null;index:idx_budget_period,unique" json:"period"` // yyyy-mm
	Amount     int64  `gorm:"not null" json:"amount"`
}
