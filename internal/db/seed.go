package db

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"moneynote/internal/model"
)

// Seed inserts default reference data. It is idempotent: existing rows are kept.
func Seed(gdb *gorm.DB, baseCurrency string) error {
	if err := seedCurrencies(gdb); err != nil {
		return err
	}
	if err := seedBaseRate(gdb, baseCurrency); err != nil {
		return err
	}
	if err := seedCategories(gdb); err != nil {
		return err
	}
	return seedMemberCredentials(gdb)
}

// seedMemberCredentials sets up the two fixed per-member login PINs:
// 4862 → 哈基米, 1793 → 米基哈. Idempotent: members are matched by name and a
// credential is only created when one does not already exist for that member.
func seedMemberCredentials(gdb *gorm.DB) error {
	defaults := []struct {
		name string
		pin  string
	}{
		{"哈基米", "4862"},
		{"米基哈", "1793"},
	}
	for i, d := range defaults {
		member, err := ensureMember(gdb, d.name, i)
		if err != nil {
			return err
		}
		var count int64
		if err := gdb.Model(&model.MemberCredential{}).
			Where("member_id = ?", member.ID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(d.pin), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if err := gdb.Create(&model.MemberCredential{
			MemberID: member.ID,
			PINHash:  string(hash),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func ensureMember(gdb *gorm.DB, name string, sort int) (*model.Member, error) {
	var m model.Member
	err := gdb.Where("name = ?", name).First(&m).Error
	if err == nil {
		return &m, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	m = model.Member{Name: name, Sort: sort}
	if err := gdb.Create(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func seedCurrencies(gdb *gorm.DB) error {
	currencies := []model.Currency{
		{Code: "CNY", Name: "人民币", Symbol: "¥", DecimalDigits: 2},
		{Code: "USD", Name: "美元", Symbol: "$", DecimalDigits: 2},
		{Code: "HKD", Name: "港元", Symbol: "HK$", DecimalDigits: 2},
		{Code: "EUR", Name: "欧元", Symbol: "€", DecimalDigits: 2},
		{Code: "JPY", Name: "日元", Symbol: "¥", DecimalDigits: 0},
		{Code: "GBP", Name: "英镑", Symbol: "£", DecimalDigits: 2},
	}
	return gdb.Clauses(clause.OnConflict{DoNothing: true}).Create(&currencies).Error
}

func seedBaseRate(gdb *gorm.DB, base string) error {
	rate := model.ExchangeRate{
		CurrencyCode: base,
		Date:         time.Now().Format("2006-01-02"),
		RateToBase:   model.RateScale,
		Source:       "base",
		UpdatedAt:    time.Now(),
	}
	return gdb.Clauses(clause.OnConflict{DoNothing: true}).Create(&rate).Error
}

func seedCategories(gdb *gorm.DB) error {
	var count int64
	if err := gdb.Model(&model.Category{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	expense := []string{"餐饮", "交通", "购物", "居住", "娱乐", "医疗", "教育", "通讯", "其他"}
	income := []string{"工资", "奖金", "理财", "兼职", "红包", "其他"}

	cats := make([]model.Category, 0, len(expense)+len(income))
	for i, n := range expense {
		cats = append(cats, model.Category{Name: n, Kind: model.CategoryExpense, Sort: i})
	}
	for i, n := range income {
		cats = append(cats, model.Category{Name: n, Kind: model.CategoryIncome, Sort: i})
	}
	return gdb.Create(&cats).Error
}
