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

// AssetMarket distinguishes equity markets so a future price provider can route
// a symbol to the right data source. Only meaningful for stocks/funds.
type AssetMarket string

const (
	MarketCN AssetMarket = "cn" // A股
	MarketHK AssetMarket = "hk" // 港股
	MarketUS AssetMarket = "us" // 美股
)

// Holding is an investment position inside an investment account.
// Quantity is scaled by QuantityScale; AvgCost and CurrentPrice are in the
// holding currency's minor units.
type Holding struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	AccountID      uint        `gorm:"index" json:"accountId"`
	AssetKind      AssetKind   `gorm:"size:10;not null" json:"assetKind"`
	Market         AssetMarket `gorm:"size:4" json:"market"` // cn/hk/us, for stocks
	Symbol         string      `gorm:"index" json:"symbol"`
	Name           string      `json:"name"`
	Quantity       int64       `json:"quantity"`
	AvgCost        int64       `json:"avgCost"`
	CurrencyCode   string      `gorm:"size:3;not null;default:CNY" json:"currencyCode"`
	CurrentPrice   int64       `json:"currentPrice"`
	PriceUpdatedAt time.Time   `json:"priceUpdatedAt"`
}
