package service

import (
	"errors"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// BudgetView decorates a budget with the amount already spent in its period and
// the remaining headroom (both base-currency minor units).
type BudgetView struct {
	model.Budget
	CategoryName string `json:"categoryName"`
	Spent        int64  `json:"spent"`
	Remaining    int64  `json:"remaining"`
}

// spentForPeriod returns expense total (base) for a period, optionally scoped
// to one category.
func spentForPeriod(db *gorm.DB, period string, categoryID *uint) (int64, error) {
	q := db.Model(&model.Transaction{}).
		Where("type = ? AND substr(date,1,7) = ?", model.TxnExpense, period)
	if categoryID != nil {
		q = q.Where("category_id = ?", *categoryID)
	}
	var total *int64
	if err := q.Select("SUM(amount_base)").Scan(&total).Error; err != nil {
		return 0, err
	}
	if total == nil {
		return 0, nil
	}
	return *total, nil
}

// ListBudgets returns budgets for a period with spend progress.
func ListBudgets(db *gorm.DB, period string) ([]BudgetView, error) {
	var budgets []model.Budget
	if err := db.Where("period = ?", period).Order("category_id").Find(&budgets).Error; err != nil {
		return nil, err
	}
	names, err := categoryNames(db)
	if err != nil {
		return nil, err
	}
	views := make([]BudgetView, 0, len(budgets))
	for _, b := range budgets {
		spent, err := spentForPeriod(db, period, b.CategoryID)
		if err != nil {
			return nil, err
		}
		name := "总预算"
		if b.CategoryID != nil {
			if n, ok := names[*b.CategoryID]; ok {
				name = n
			}
		}
		views = append(views, BudgetView{
			Budget:       b,
			CategoryName: name,
			Spent:        spent,
			Remaining:    b.Amount - spent,
		})
	}
	return views, nil
}

// SetBudget upserts a budget for a period (categoryID nil = overall budget).
// An amount of 0 removes the budget.
func SetBudget(db *gorm.DB, period string, categoryID *uint, amount int64) (*model.Budget, error) {
	q := db.Where("period = ?", period)
	if categoryID == nil {
		q = q.Where("category_id IS NULL")
	} else {
		q = q.Where("category_id = ?", *categoryID)
	}
	var b model.Budget
	err := q.First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if amount <= 0 {
			return nil, nil
		}
		b = model.Budget{Period: period, CategoryID: categoryID, Amount: amount}
		return &b, db.Create(&b).Error
	}
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, db.Delete(&b).Error
	}
	b.Amount = amount
	return &b, db.Save(&b).Error
}

// DeleteBudget removes a budget by id.
func DeleteBudget(db *gorm.DB, id uint) error {
	return db.Delete(&model.Budget{}, id).Error
}
