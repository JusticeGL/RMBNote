package model

// AccountType enumerates the kinds of accounts a family can track.
type AccountType string

const (
	AccountCash       AccountType = "cash"
	AccountBank       AccountType = "bank"
	AccountCredit     AccountType = "credit"
	AccountEWallet    AccountType = "ewallet"
	AccountInvestment AccountType = "investment"
	AccountLiability  AccountType = "liability"
)

// Account is a place where money lives. Balance is a cached value kept in the
// account's own currency (minor units) and updated transactionally on writes.
type Account struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	Name           string      `gorm:"not null" json:"name"`
	Type           AccountType `gorm:"size:20;not null" json:"type"`
	CurrencyCode   string      `gorm:"size:3;not null;default:CNY" json:"currencyCode"`
	InitialBalance int64       `gorm:"default:0" json:"initialBalance"`
	Balance        int64       `gorm:"default:0" json:"balance"`
	Icon           string      `json:"icon"`
	InNetWorth     bool        `gorm:"default:true" json:"inNetWorth"`
	Archived       bool        `gorm:"default:false" json:"archived"`
	Sort           int         `json:"sort"`
}
