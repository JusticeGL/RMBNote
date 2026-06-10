package model

// RecurringFreq enumerates how often a recurring transaction fires.
type RecurringFreq string

const (
	RecurringMonthly RecurringFreq = "monthly"
	RecurringWeekly  RecurringFreq = "weekly"
	RecurringDaily   RecurringFreq = "daily"
)

// Recurring is a template that the scheduler materialises into real
// transactions on a fixed cadence (salary, rent, subscriptions). The
// transaction payload is stored as JSON so the template can carry the full set
// of transaction fields without a rigid schema.
type Recurring struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Name         string        `gorm:"not null" json:"name"`
	Freq         RecurringFreq `gorm:"size:10;not null" json:"freq"`
	DayOfMonth   int           `json:"dayOfMonth"` // for monthly: 1-28
	Weekday      int           `json:"weekday"`    // for weekly: 0=Sun .. 6=Sat
	TemplateJSON string        `gorm:"type:text" json:"-"`
	NextRun      string        `gorm:"size:10;index" json:"nextRun"` // yyyy-mm-dd
	Enabled      bool          `gorm:"default:true" json:"enabled"`
}
