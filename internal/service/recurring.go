package service

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// RecurringTemplate is the transaction payload a recurring rule materialises.
// It mirrors TxnInput but omits the date, which the scheduler supplies.
type RecurringTemplate struct {
	Type        model.TxnType `json:"type"`
	Amount      int64         `json:"amount"`
	AccountID   uint          `json:"accountId"`
	ToAccountID *uint         `json:"toAccountId"`
	ToAmount    int64         `json:"toAmount"`
	CategoryID  *uint         `json:"categoryId"`
	MemberID    *uint         `json:"memberId"`
	Payee       string        `json:"payee"`
	Note        string        `json:"note"`
	TagIDs      []uint        `json:"tagIds"`
}

// RecurringView pairs a recurring rule with its decoded template.
type RecurringView struct {
	model.Recurring
	Template RecurringTemplate `json:"template"`
}

func decodeTemplate(s string) RecurringTemplate {
	var t RecurringTemplate
	_ = json.Unmarshal([]byte(s), &t)
	return t
}

// ListRecurrings returns all recurring rules with decoded templates.
func ListRecurrings(db *gorm.DB) ([]RecurringView, error) {
	var rs []model.Recurring
	if err := db.Order("id").Find(&rs).Error; err != nil {
		return nil, err
	}
	views := make([]RecurringView, 0, len(rs))
	for _, r := range rs {
		views = append(views, RecurringView{Recurring: r, Template: decodeTemplate(r.TemplateJSON)})
	}
	return views, nil
}

// CreateRecurring stores a rule, computing its first run from today.
func CreateRecurring(db *gorm.DB, r *model.Recurring, tpl RecurringTemplate, today string) (*model.Recurring, error) {
	b, err := json.Marshal(tpl)
	if err != nil {
		return nil, err
	}
	r.TemplateJSON = string(b)
	if r.NextRun == "" {
		r.NextRun = firstRun(r, today)
	}
	return r, db.Create(r).Error
}

// UpdateRecurring overwrites a rule and its template.
func UpdateRecurring(db *gorm.DB, id uint, in *model.Recurring, tpl RecurringTemplate, today string) (*model.Recurring, error) {
	var r model.Recurring
	if err := db.First(&r, id).Error; err != nil {
		return nil, err
	}
	b, err := json.Marshal(tpl)
	if err != nil {
		return nil, err
	}
	r.Name = in.Name
	r.Freq = in.Freq
	r.DayOfMonth = in.DayOfMonth
	r.Weekday = in.Weekday
	r.Enabled = in.Enabled
	r.TemplateJSON = string(b)
	if in.NextRun != "" {
		r.NextRun = in.NextRun
	} else {
		r.NextRun = firstRun(&r, today)
	}
	return &r, db.Save(&r).Error
}

// DeleteRecurring removes a rule.
func DeleteRecurring(db *gorm.DB, id uint) error {
	return db.Delete(&model.Recurring{}, id).Error
}

// RunDueRecurring fires every enabled rule whose NextRun is on or before today,
// catching up if several periods elapsed. Returns how many transactions it
// created. Rules only ever fire on this schedule — there is no manual trigger.
func RunDueRecurring(db *gorm.DB, base, today string) (int, error) {
	var rules []model.Recurring
	if err := db.Where("enabled = ? AND next_run <= ?", true, today).Find(&rules).Error; err != nil {
		return 0, err
	}
	count := 0
	for i := range rules {
		r := &rules[i]
		// Guard against pathological loops; at most one year of daily catch-up.
		for guard := 0; r.NextRun <= today && guard < 400; guard++ {
			occurrence := r.NextRun
			next := advance(r.Freq, occurrence)
			// Create the transaction and advance the cursor in one atomic unit:
			// a failure or crash must never leave a posted entry while NextRun
			// stays put, which would re-post the same occurrence next run.
			err := db.Transaction(func(tx *gorm.DB) error {
				if _, err := materialise(tx, base, r, occurrence); err != nil {
					return err
				}
				return tx.Model(&model.Recurring{}).Where("id = ?", r.ID).
					Update("next_run", next).Error
			})
			if err != nil {
				return count, err
			}
			r.NextRun = next
			count++
		}
	}
	return count, nil
}

func materialise(db *gorm.DB, base string, r *model.Recurring, date string) (*model.Transaction, error) {
	tpl := decodeTemplate(r.TemplateJSON)
	in := &TxnInput{
		Type:        tpl.Type,
		Amount:      tpl.Amount,
		AccountID:   tpl.AccountID,
		ToAccountID: tpl.ToAccountID,
		ToAmount:    tpl.ToAmount,
		CategoryID:  tpl.CategoryID,
		MemberID:    tpl.MemberID,
		Date:        date,
		Payee:       tpl.Payee,
		Note:        tpl.Note,
		TagIDs:      tpl.TagIDs,
	}
	return CreateTransaction(db, base, in)
}

// firstRun computes the first fire date on or after today for a rule.
func firstRun(r *model.Recurring, today string) string {
	t, err := time.Parse("2006-01-02", today)
	if err != nil {
		return today
	}
	switch r.Freq {
	case model.RecurringMonthly:
		day := clampDay(r.DayOfMonth)
		candidate := time.Date(t.Year(), t.Month(), day, 0, 0, 0, 0, t.Location())
		if candidate.Before(t) {
			candidate = candidate.AddDate(0, 1, 0)
		}
		return candidate.Format("2006-01-02")
	case model.RecurringWeekly:
		diff := (r.Weekday - int(t.Weekday()) + 7) % 7
		return t.AddDate(0, 0, diff).Format("2006-01-02")
	default: // daily
		return today
	}
}

// advance returns the next fire date after the given date for a frequency.
func advance(freq model.RecurringFreq, date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	switch freq {
	case model.RecurringMonthly:
		return t.AddDate(0, 1, 0).Format("2006-01-02")
	case model.RecurringWeekly:
		return t.AddDate(0, 0, 7).Format("2006-01-02")
	default: // daily
		return t.AddDate(0, 0, 1).Format("2006-01-02")
	}
}

func clampDay(d int) int {
	if d < 1 {
		return 1
	}
	if d > 28 {
		return 28
	}
	return d
}
