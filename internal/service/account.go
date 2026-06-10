package service

import (
	"errors"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// ErrCurrencyLocked indicates an account's currency cannot be changed because
// existing transactions and balances are denominated in the old currency.
var ErrCurrencyLocked = errors.New("账户已有交易或持仓，无法更改币种")

// AccountView decorates an account with its balance converted to base currency.
type AccountView struct {
	model.Account
	BalanceBase int64 `json:"balanceBase"`
}

// ListAccounts returns accounts (optionally including archived) with each
// balance converted to the base currency at today's rate.
func ListAccounts(db *gorm.DB, base, today string, includeArchived bool) ([]AccountView, error) {
	q := db.Order("sort, id")
	if !includeArchived {
		q = q.Where("archived = ?", false)
	}
	var accounts []model.Account
	if err := q.Find(&accounts).Error; err != nil {
		return nil, err
	}
	views := make([]AccountView, 0, len(accounts))
	for _, a := range accounts {
		baseBal, err := convertToBase(db, a.Balance, a.CurrencyCode, today, base)
		if err != nil {
			return nil, err
		}
		views = append(views, AccountView{Account: a, BalanceBase: baseBal})
	}
	return views, nil
}

// CreateAccount inserts an account, seeding the cached balance from the
// initial balance.
func CreateAccount(db *gorm.DB, a *model.Account) error {
	a.Balance = a.InitialBalance
	return db.Create(a).Error
}

// UpdateAccount overwrites editable fields. Changing InitialBalance shifts the
// cached balance by the same delta so existing transactions stay consistent.
func UpdateAccount(db *gorm.DB, id uint, in *model.Account) (*model.Account, error) {
	var a model.Account
	if err := db.First(&a, id).Error; err != nil {
		return nil, err
	}
	// Changing the currency would silently reinterpret historical amounts and
	// the cached balance, so forbid it once the account is referenced.
	if in.CurrencyCode != a.CurrencyCode {
		referenced, err := accountReferenced(db, id)
		if err != nil {
			return nil, err
		}
		if referenced {
			return nil, ErrCurrencyLocked
		}
	}
	delta := in.InitialBalance - a.InitialBalance
	a.Name = in.Name
	a.Type = in.Type
	a.CurrencyCode = in.CurrencyCode
	a.InitialBalance = in.InitialBalance
	a.Balance += delta
	a.Icon = in.Icon
	a.InNetWorth = in.InNetWorth
	a.Archived = in.Archived
	a.Sort = in.Sort
	return &a, db.Save(&a).Error
}

// DeleteAccount removes an account unless it is referenced by a transaction or
// holds investment positions.
func DeleteAccount(db *gorm.DB, id uint) error {
	referenced, err := accountReferenced(db, id)
	if err != nil {
		return err
	}
	if referenced {
		return ErrInUse
	}
	return db.Delete(&model.Account{}, id).Error
}

// accountReferenced reports whether any transaction (on either leg) or holding
// points at the account.
func accountReferenced(db *gorm.DB, id uint) (bool, error) {
	var n int64
	if err := db.Model(&model.Transaction{}).
		Where("account_id = ? OR to_account_id = ?", id, id).Count(&n).Error; err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if err := db.Model(&model.Holding{}).Where("account_id = ?", id).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}
