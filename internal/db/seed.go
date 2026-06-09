package db

import (
	"time"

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
	return seedCategories(gdb)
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
