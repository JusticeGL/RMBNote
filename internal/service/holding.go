package service

import (
	"time"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// HoldingView decorates a holding with computed valuation figures. All *Value
// fields are in minor units; *Base fields are converted to the base currency.
type HoldingView struct {
	model.Holding
	MarketValue     int64 `json:"marketValue"`     // qty * price, holding currency
	MarketValueBase int64 `json:"marketValueBase"` // converted to base
	CostValue       int64 `json:"costValue"`       // qty * avgCost, holding currency
	ProfitLoss      int64 `json:"profitLoss"`      // marketValue - costValue
}

func valueOf(quantity, priceMinor int64) int64 {
	return mulDivRound(quantity, priceMinor, model.QuantityScale)
}

func viewHolding(db *gorm.DB, base, today string, h model.Holding) (HoldingView, error) {
	market := valueOf(h.Quantity, h.CurrentPrice)
	cost := valueOf(h.Quantity, h.AvgCost)
	marketBase, err := convertToBase(db, market, h.CurrencyCode, today, base)
	if err != nil {
		return HoldingView{}, err
	}
	return HoldingView{
		Holding:         h,
		MarketValue:     market,
		MarketValueBase: marketBase,
		CostValue:       cost,
		ProfitLoss:      market - cost,
	}, nil
}

// ListHoldings returns holdings (optionally for one account) with valuations.
func ListHoldings(db *gorm.DB, base, today string, accountID uint) ([]HoldingView, error) {
	q := db.Order("id")
	if accountID != 0 {
		q = q.Where("account_id = ?", accountID)
	}
	var holdings []model.Holding
	if err := q.Find(&holdings).Error; err != nil {
		return nil, err
	}
	views := make([]HoldingView, 0, len(holdings))
	for _, h := range holdings {
		view, err := viewHolding(db, base, today, h)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

// CreateHolding inserts a holding, stamping the price time when a price is set.
func CreateHolding(db *gorm.DB, h *model.Holding) error {
	if h.CurrentPrice != 0 {
		h.PriceUpdatedAt = time.Now()
	}
	return db.Create(h).Error
}

// UpdateHolding overwrites editable fields of a holding.
func UpdateHolding(db *gorm.DB, id uint, in *model.Holding) (*model.Holding, error) {
	var h model.Holding
	if err := db.First(&h, id).Error; err != nil {
		return nil, err
	}
	priceChanged := in.CurrentPrice != h.CurrentPrice
	h.AccountID = in.AccountID
	h.AssetKind = in.AssetKind
	h.Market = in.Market
	h.Symbol = in.Symbol
	h.Name = in.Name
	h.Quantity = in.Quantity
	h.AvgCost = in.AvgCost
	h.CurrencyCode = in.CurrencyCode
	h.CurrentPrice = in.CurrentPrice
	if priceChanged {
		h.PriceUpdatedAt = time.Now()
	}
	return &h, db.Save(&h).Error
}

// UpdateHoldingPrice sets just the current price and timestamp.
func UpdateHoldingPrice(db *gorm.DB, id uint, price int64) (*model.Holding, error) {
	var h model.Holding
	if err := db.First(&h, id).Error; err != nil {
		return nil, err
	}
	h.CurrentPrice = price
	h.PriceUpdatedAt = time.Now()
	return &h, db.Save(&h).Error
}

// DeleteHolding removes a holding.
func DeleteHolding(db *gorm.DB, id uint) error {
	return db.Delete(&model.Holding{}, id).Error
}
