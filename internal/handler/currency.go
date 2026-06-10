package handler

import (
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// CurrencyHandler exposes currency and exchange-rate management.
type CurrencyHandler struct {
	db   *gorm.DB
	base string
}

// NewCurrencyHandler constructs a CurrencyHandler.
func NewCurrencyHandler(db *gorm.DB, base string) *CurrencyHandler {
	return &CurrencyHandler{db: db, base: base}
}

// ListCurrencies returns all currencies.
func (h *CurrencyHandler) ListCurrencies(c *gin.Context) {
	cs, err := service.ListCurrencies(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, cs)
}

// UpsertCurrency creates or updates a currency.
func (h *CurrencyHandler) UpsertCurrency(c *gin.Context) {
	var cur model.Currency
	if err := c.ShouldBindJSON(&cur); err != nil || len(cur.Code) < 2 {
		fail(c, http.StatusBadRequest, "币种代码必填")
		return
	}
	if err := service.UpsertCurrency(h.db, &cur); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, cur)
}

// ListRates returns the latest rate per currency.
func (h *CurrencyHandler) ListRates(c *gin.Context) {
	rates, err := service.ListLatestRates(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"base": h.base, "scale": model.RateScale, "rates": rates})
}

// SetRate upserts a manual rate. `rate` is base-currency units per one unit of
// the given currency (e.g. 7.15 for USD when base is CNY).
func (h *CurrencyHandler) SetRate(c *gin.Context) {
	var req struct {
		CurrencyCode string  `json:"currencyCode"`
		Date         string  `json:"date"`
		Rate         float64 `json:"rate"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.CurrencyCode == "" || req.Rate <= 0 {
		fail(c, http.StatusBadRequest, "币种与汇率必填且汇率为正")
		return
	}
	date := req.Date
	if date == "" {
		date = today()
	}
	scaled := int64(math.Round(req.Rate * float64(model.RateScale)))
	if err := service.SetRate(h.db, req.CurrencyCode, date, scaled, "manual"); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"currencyCode": req.CurrencyCode, "date": date, "rateToBase": scaled})
}
