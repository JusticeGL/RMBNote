package service

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"moneynote/internal/model"
)

// ListTags returns all tags ordered by name.
func ListTags(db *gorm.DB) ([]model.Tag, error) {
	var tags []model.Tag
	err := db.Order("name").Find(&tags).Error
	return tags, err
}

// CreateTag inserts a tag, returning the existing one if the name is taken.
func CreateTag(db *gorm.DB, name string) (*model.Tag, error) {
	t := model.Tag{Name: name}
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoNothing: true,
	}).Create(&t).Error
	if err != nil {
		return nil, err
	}
	if t.ID == 0 {
		// Conflict: load the existing row.
		if err := db.Where("name = ?", name).First(&t).Error; err != nil {
			return nil, err
		}
	}
	return &t, nil
}

// DeleteTag removes a tag and its transaction associations.
func DeleteTag(db *gorm.DB, id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM txn_tags WHERE tag_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Tag{}, id).Error
	})
}
