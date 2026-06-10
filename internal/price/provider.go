// Package price fetches market data (currently FX rates) from pluggable
// providers. Every fetch is best-effort: when the network is unavailable the
// app keeps working with manually entered rates and prices.
package price

import (
	"math"
	"time"

	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// RateProvider fetches how many base-currency units equal one unit of each
// other currency, keyed by currency code.
type RateProvider interface {
	Name() string
	FetchRates(base string, codes []string) (map[string]float64, error)
}

// defaultProvider is the FX source used by RefreshAll.
var defaultProvider RateProvider = Frankfurter{}

// RefreshAll updates exchange rates for every known currency using the default
// provider, writing today's rows. It is a no-op-safe best effort: a provider
// error is returned for logging but leaves existing rates intact.
func RefreshAll(db *gorm.DB, base string) error {
	var currencies []model.Currency
	if err := db.Find(&currencies).Error; err != nil {
		return err
	}
	codes := make([]string, 0, len(currencies))
	for _, c := range currencies {
		if c.Code != base {
			codes = append(codes, c.Code)
		}
	}
	if len(codes) == 0 {
		return nil
	}
	rates, err := defaultProvider.FetchRates(base, codes)
	if err != nil {
		return err
	}
	today := time.Now().Format("2006-01-02")
	for code, perUnit := range rates {
		if perUnit <= 0 {
			continue
		}
		scaled := int64(math.Round(perUnit * float64(model.RateScale)))
		if err := service.SetRate(db, code, today, scaled, defaultProvider.Name()); err != nil {
			return err
		}
	}
	return nil
}
