package service

import (
	"gorm.io/gorm"

	"moneynote/internal/model"
)

// ListCategories returns categories, optionally filtered by kind, ordered for
// stable tree rendering (parents before children handled client-side).
func ListCategories(db *gorm.DB, kind string) ([]model.Category, error) {
	q := db.Order("sort, id")
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	var cats []model.Category
	err := q.Find(&cats).Error
	return cats, err
}

// CreateCategory inserts a category.
func CreateCategory(db *gorm.DB, c *model.Category) error {
	return db.Create(c).Error
}

// UpdateCategory overwrites editable fields.
func UpdateCategory(db *gorm.DB, id uint, in *model.Category) (*model.Category, error) {
	var c model.Category
	if err := db.First(&c, id).Error; err != nil {
		return nil, err
	}
	c.Name = in.Name
	c.Kind = in.Kind
	c.ParentID = in.ParentID
	c.Icon = in.Icon
	c.Sort = in.Sort
	return &c, db.Save(&c).Error
}

// DeleteCategory removes a category unless it is referenced by a transaction or
// has child categories.
func DeleteCategory(db *gorm.DB, id uint) error {
	var n int64
	if err := db.Model(&model.Transaction{}).Where("category_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrInUse
	}
	if err := db.Model(&model.Category{}).Where("parent_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrInUse
	}
	return db.Delete(&model.Category{}, id).Error
}
