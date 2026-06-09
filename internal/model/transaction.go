package model

import "time"

// TxnType enumerates the kinds of transactions.
type TxnType string

const (
	TxnIncome   TxnType = "income"
	TxnExpense  TxnType = "expense"
	TxnTransfer TxnType = "transfer"
)

// Transaction records a single money movement. Amount is in the source
// account's currency; AmountBase is the value converted to the base currency
// at RateUsed, locked at write time so historical reports stay stable.
type Transaction struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Type         TxnType   `gorm:"size:10;not null;index" json:"type"`
	Amount       int64     `gorm:"not null" json:"amount"`
	CurrencyCode string    `gorm:"size:3;not null" json:"currencyCode"`
	AmountBase   int64     `gorm:"not null" json:"amountBase"`
	RateUsed     int64     `json:"rateUsed"`
	AccountID    uint      `gorm:"index" json:"accountId"`
	ToAccountID  *uint     `json:"toAccountId"`
	ToAmount     int64     `json:"toAmount"`
	CategoryID   *uint     `gorm:"index" json:"categoryId"`
	MemberID     *uint     `gorm:"index" json:"memberId"`
	Date         string    `gorm:"size:10;not null;index" json:"date"` // yyyy-mm-dd
	Payee        string    `json:"payee"`
	Note         string    `json:"note"`
	Tags         []Tag     `gorm:"many2many:txn_tags;" json:"tags"`
	CreatedAt    time.Time `json:"createdAt"`
}
