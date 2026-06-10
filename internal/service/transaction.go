package service

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// Transaction validation errors.
var (
	ErrBadTxnType    = errors.New("交易类型无效")
	ErrBadAmount     = errors.New("金额必须大于 0")
	ErrAccountNeeded = errors.New("账户不存在")
	ErrBadTransfer   = errors.New("转账需要不同的转入账户与到账金额")
	ErrBadDate       = errors.New("日期格式必须为 yyyy-mm-dd")
)

// TxnInput is the normalized payload for creating or updating a transaction.
// Amounts are in the relevant account's currency (minor units).
type TxnInput struct {
	Type        model.TxnType
	Amount      int64
	AccountID   uint
	ToAccountID *uint
	ToAmount    int64
	CategoryID  *uint
	MemberID    *uint
	Date        string
	Payee       string
	Note        string
	TagIDs      []uint
}

// TxnFilter narrows a transaction listing.
type TxnFilter struct {
	DateFrom   string
	DateTo     string
	AccountID  uint
	CategoryID uint
	MemberID   uint
	TagID      uint
	Type       string
	Page       int
	Limit      int
}

func validateTxn(db *gorm.DB, in *TxnInput) (*model.Account, error) {
	switch in.Type {
	case model.TxnIncome, model.TxnExpense, model.TxnTransfer:
	default:
		return nil, ErrBadTxnType
	}
	if in.Amount <= 0 {
		return nil, ErrBadAmount
	}
	// The whole ledger relies on yyyy-mm-dd string ordering and substr() month
	// slicing, so reject anything that doesn't parse as that exact format.
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		return nil, ErrBadDate
	}
	var acct model.Account
	if err := db.First(&acct, in.AccountID).Error; err != nil {
		return nil, ErrAccountNeeded
	}
	if in.Type == model.TxnTransfer {
		if in.ToAccountID == nil || *in.ToAccountID == in.AccountID || in.ToAmount <= 0 {
			return nil, ErrBadTransfer
		}
		var to model.Account
		if err := db.First(&to, *in.ToAccountID).Error; err != nil {
			return nil, ErrAccountNeeded
		}
	}
	return &acct, nil
}

// addBalance atomically shifts an account's cached balance.
func addBalance(tx *gorm.DB, accountID uint, delta int64) error {
	return tx.Model(&model.Account{}).Where("id = ?", accountID).
		UpdateColumn("balance", gorm.Expr("balance + ?", delta)).Error
}

// applyBalance applies (sign=+1) or reverses (sign=-1) a transaction's effect
// on the relevant account balances.
func applyBalance(tx *gorm.DB, t *model.Transaction, sign int64) error {
	switch t.Type {
	case model.TxnIncome:
		return addBalance(tx, t.AccountID, sign*t.Amount)
	case model.TxnExpense:
		return addBalance(tx, t.AccountID, -sign*t.Amount)
	case model.TxnTransfer:
		if err := addBalance(tx, t.AccountID, -sign*t.Amount); err != nil {
			return err
		}
		if t.ToAccountID != nil {
			return addBalance(tx, *t.ToAccountID, sign*t.ToAmount)
		}
	}
	return nil
}

// buildTxn maps an input onto a transaction model, computing the base-currency
// amount and locking the rate used.
func buildTxn(db *gorm.DB, base string, in *TxnInput, acct *model.Account, t *model.Transaction) error {
	t.Type = in.Type
	t.Amount = in.Amount
	t.CurrencyCode = acct.CurrencyCode
	t.AccountID = in.AccountID
	t.Date = in.Date
	t.Payee = in.Payee
	t.Note = in.Note
	t.CategoryID = in.CategoryID
	t.MemberID = in.MemberID
	if in.Type == model.TxnTransfer {
		t.ToAccountID = in.ToAccountID
		t.ToAmount = in.ToAmount
	} else {
		t.ToAccountID = nil
		t.ToAmount = 0
	}
	amountBase, rateUsed, err := Convert(db, in.Amount, acct.CurrencyCode, in.Date, base)
	if err != nil {
		return err
	}
	t.AmountBase = amountBase
	t.RateUsed = rateUsed
	return nil
}

func setTags(tx *gorm.DB, t *model.Transaction, tagIDs []uint) error {
	tags := make([]model.Tag, 0, len(tagIDs))
	for _, id := range tagIDs {
		tags = append(tags, model.Tag{ID: id})
	}
	return tx.Model(t).Association("Tags").Replace(tags)
}

// CreateTransaction inserts a transaction and updates account balances inside a
// single database transaction.
func CreateTransaction(db *gorm.DB, base string, in *TxnInput) (*model.Transaction, error) {
	acct, err := validateTxn(db, in)
	if err != nil {
		return nil, err
	}
	var t model.Transaction
	if err := buildTxn(db, base, in, acct, &t); err != nil {
		return nil, err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&t).Error; err != nil {
			return err
		}
		if err := applyBalance(tx, &t, +1); err != nil {
			return err
		}
		return setTags(tx, &t, in.TagIDs)
	})
	if err != nil {
		return nil, err
	}
	return getTransaction(db, t.ID)
}

// UpdateTransaction reverses the old effect, applies the new values, and
// reapplies the effect, all atomically.
func UpdateTransaction(db *gorm.DB, base string, id uint, in *TxnInput) (*model.Transaction, error) {
	acct, err := validateTxn(db, in)
	if err != nil {
		return nil, err
	}
	var old model.Transaction
	if err := db.First(&old, id).Error; err != nil {
		return nil, err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := applyBalance(tx, &old, -1); err != nil {
			return err
		}
		if err := buildTxn(tx, base, in, acct, &old); err != nil {
			return err
		}
		if err := tx.Save(&old).Error; err != nil {
			return err
		}
		if err := applyBalance(tx, &old, +1); err != nil {
			return err
		}
		return setTags(tx, &old, in.TagIDs)
	})
	if err != nil {
		return nil, err
	}
	return getTransaction(db, id)
}

// DeleteTransaction removes a transaction and reverses its balance effect.
func DeleteTransaction(db *gorm.DB, id uint) error {
	var t model.Transaction
	if err := db.First(&t, id).Error; err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := applyBalance(tx, &t, -1); err != nil {
			return err
		}
		if err := tx.Model(&t).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(&t).Error
	})
}

func getTransaction(db *gorm.DB, id uint) (*model.Transaction, error) {
	var t model.Transaction
	err := db.Preload("Tags").First(&t, id).Error
	return &t, err
}

// ListTransactions returns a filtered, paginated page plus the total count.
func ListTransactions(db *gorm.DB, f TxnFilter) ([]model.Transaction, int64, error) {
	q := db.Model(&model.Transaction{})
	if f.DateFrom != "" {
		q = q.Where("date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("date <= ?", f.DateTo)
	}
	if f.AccountID != 0 {
		q = q.Where("account_id = ? OR to_account_id = ?", f.AccountID, f.AccountID)
	}
	if f.CategoryID != 0 {
		q = q.Where("category_id = ?", f.CategoryID)
	}
	if f.MemberID != 0 {
		q = q.Where("member_id = ?", f.MemberID)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.TagID != 0 {
		q = q.Where("id IN (SELECT transaction_id FROM txn_tags WHERE tag_id = ?)", f.TagID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	var items []model.Transaction
	err := q.Preload("Tags").
		Order("date DESC, id DESC").
		Limit(f.Limit).Offset((f.Page - 1) * f.Limit).
		Find(&items).Error
	return items, total, err
}
