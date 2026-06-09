package model

import "time"

// Currency is a supported currency. Code is ISO 4217 (e.g. CNY, USD).
type Currency struct {
	Code          string `gorm:"primaryKey;size:3" json:"code"`
	Name          string `json:"name"`
	Symbol        string `json:"symbol"`
	DecimalDigits int    `gorm:"default:2" json:"decimalDigits"`
}

// ExchangeRate stores a currency's rate to the base currency on a given date.
// RateToBase is scaled by RateScale and expresses how many base-currency units
// equal one unit of CurrencyCode.
type ExchangeRate struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CurrencyCode string    `gorm:"size:3;index:idx_rate_ccy_date,unique" json:"currencyCode"`
	Date         string    `gorm:"size:10;index:idx_rate_ccy_date,unique" json:"date"` // yyyy-mm-dd
	RateToBase   int64     `json:"rateToBase"`
	Source       string    `json:"source"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
