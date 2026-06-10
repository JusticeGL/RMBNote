package service

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"moneynote/internal/model"
)

// ListCurrencies returns all known currencies.
func ListCurrencies(db *gorm.DB) ([]model.Currency, error) {
	var cs []model.Currency
	err := db.Order("code").Find(&cs).Error
	return cs, err
}

// UpsertCurrency inserts or updates a currency definition.
func UpsertCurrency(db *gorm.DB, c *model.Currency) error {
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "symbol", "decimal_digits"}),
	}).Create(c).Error
}

// RateView is the latest rate for a currency in human-readable scaled form.
type RateView struct {
	CurrencyCode string `json:"currencyCode"`
	Date         string `json:"date"`
	RateToBase   int64  `json:"rateToBase"` // scaled by model.RateScale
	Source       string `json:"source"`
}

// ListLatestRates returns the most recent rate row per currency.
func ListLatestRates(db *gorm.DB) ([]RateView, error) {
	var rates []model.ExchangeRate
	// Group by currency taking the row with the greatest date.
	err := db.Raw(`
		SELECT e.* FROM exchange_rates e
		JOIN (
			SELECT currency_code, MAX(date) AS d
			FROM exchange_rates GROUP BY currency_code
		) m ON e.currency_code = m.currency_code AND e.date = m.d
		ORDER BY e.currency_code`).Scan(&rates).Error
	if err != nil {
		return nil, err
	}
	views := make([]RateView, 0, len(rates))
	for _, r := range rates {
		views = append(views, RateView{
			CurrencyCode: r.CurrencyCode,
			Date:         r.Date,
			RateToBase:   r.RateToBase,
			Source:       r.Source,
		})
	}
	return views, nil
}

// SetRate upserts a rate (scaled by RateScale) for a currency on a date.
func SetRate(db *gorm.DB, currencyCode, date string, rateToBase int64, source string) error {
	if source == "" {
		source = "manual"
	}
	rate := model.ExchangeRate{
		CurrencyCode: currencyCode,
		Date:         date,
		RateToBase:   rateToBase,
		Source:       source,
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "currency_code"}, {Name: "date"}},
		DoUpdates: clause.AssignmentColumns([]string{"rate_to_base", "source", "updated_at"}),
	}).Create(&rate).Error
}
