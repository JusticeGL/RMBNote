package service

import (
	"errors"
	"math"
	"math/bits"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// ErrNoRate indicates no exchange rate could be found for a currency.
var ErrNoRate = errors.New("缺少该币种的汇率")

// mulDivRound computes a*num/den with round-half-away-from-zero. The
// intermediate product a*num is carried in 128 bits so large amounts (e.g.
// rate-scaled FX or 1e8-scaled holding quantities) cannot overflow int64.
func mulDivRound(a, num, den int64) int64 {
	if den == 0 {
		return 0
	}
	// Work in unsigned magnitudes, tracking the result sign separately.
	neg := (a < 0) != (den < 0)
	ua := abs64(a)
	un := abs64(num)
	ud := abs64(den)
	if num < 0 {
		neg = !neg
	}

	hi, lo := bits.Mul64(ua, un)
	// Round half away from zero: add den/2 to the magnitude before dividing.
	half := ud / 2
	var carry uint64
	lo, carry = bits.Add64(lo, half, 0)
	hi += carry

	// bits.Div64 panics when the quotient won't fit in 64 bits. That only
	// happens for amounts far beyond any realistic ledger value; saturate
	// rather than crash the request.
	if hi >= ud {
		return saturate(neg)
	}
	q, _ := bits.Div64(hi, lo, ud)
	if q > math.MaxInt64 {
		return saturate(neg)
	}
	if neg {
		return -int64(q)
	}
	return int64(q)
}

func saturate(neg bool) int64 {
	if neg {
		return math.MinInt64
	}
	return math.MaxInt64
}

func abs64(v int64) uint64 {
	if v < 0 {
		return uint64(-v)
	}
	return uint64(v)
}

// RateOn returns the rate-to-base (scaled by RateScale) for a currency on a
// given date. The base currency is always 1. Otherwise it picks the most
// recent rate not after the date, falling back to the earliest known rate.
func RateOn(db *gorm.DB, currencyCode, date, base string) (int64, error) {
	if currencyCode == base {
		return model.RateScale, nil
	}
	var r model.ExchangeRate
	// Prefer the latest rate on or before the requested date.
	err := db.Where("currency_code = ? AND date <= ?", currencyCode, date).
		Order("date DESC").First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Fall back to the earliest rate we know about.
		err = db.Where("currency_code = ?", currencyCode).
			Order("date ASC").First(&r).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrNoRate
	}
	if err != nil {
		return 0, err
	}
	return r.RateToBase, nil
}

// Convert turns an amount in the given currency into the base currency,
// returning both the converted amount (minor units) and the rate used.
func Convert(db *gorm.DB, amount int64, currencyCode, date, base string) (amountBase, rateUsed int64, err error) {
	rate, err := RateOn(db, currencyCode, date, base)
	if err != nil {
		return 0, 0, err
	}
	if currencyCode == base {
		return amount, rate, nil
	}
	return mulDivRound(amount, rate, model.RateScale), rate, nil
}

// convertToBase converts an amount to the base currency, falling back to the
// original amount only when no rate is on file (a deliberate best-effort so the
// app keeps working offline). Genuine database errors are returned rather than
// being silently masked as a 1:1 conversion.
func convertToBase(db *gorm.DB, amount int64, currencyCode, date, base string) (int64, error) {
	v, _, err := Convert(db, amount, currencyCode, date, base)
	if errors.Is(err, ErrNoRate) {
		return amount, nil
	}
	if err != nil {
		return 0, err
	}
	return v, nil
}
