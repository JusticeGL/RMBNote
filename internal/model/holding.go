package model

import "time"

// AssetKind enumerates investable asset classes.
type AssetKind string

const (
	AssetStock  AssetKind = "stock"
	AssetFund   AssetKind = "fund"
	AssetGold   AssetKind = "gold"
	AssetCrypto AssetKind = "crypto"
	AssetForex  AssetKind = "forex"
)

// Holding is an investment position inside an investment account.
// Quantity is scaled by QuantityScale; AvgCost and CurrentPrice are in the
// holding currency's minor units.
type Holding struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	AccountID      uint      `gorm:"index" json:"accountId"`
	AssetKind      AssetKind `gorm:"size:10;not null" json:"assetKind"`
	Symbol         string    `gorm:"index" json:"symbol"`
	Name           string    `json:"name"`
	Quantity       int64     `json:"quantity"`
	AvgCost        int64     `json:"avgCost"`
	CurrencyCode   string    `gorm:"size:3;not null;default:CNY" json:"currencyCode"`
	CurrentPrice   int64     `json:"currentPrice"`
	PriceUpdatedAt time.Time `json:"priceUpdatedAt"`
}
