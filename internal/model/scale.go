package model

// Fixed-point scaling constants. All monetary and rate values are stored as
// integers to avoid floating-point rounding errors.
const (
	// MoneyScale: money stored as minor units (cents), value * 100.
	MoneyScale = 100
	// RateScale: exchange rates stored as rate * 1e8.
	RateScale = 100_000_000
	// QuantityScale: holding quantities stored as qty * 1e8.
	QuantityScale = 100_000_000
)
