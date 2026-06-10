package service

import (
	"errors"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// ErrInUse indicates a record cannot be deleted because it is referenced.
var ErrInUse = errors.New("仍被交易引用，无法删除")

// ListMembers returns all members ordered by sort then id.
func ListMembers(db *gorm.DB) ([]model.Member, error) {
	var members []model.Member
	err := db.Order("sort, id").Find(&members).Error
	return members, err
}

// CreateMember inserts a new member.
func CreateMember(db *gorm.DB, m *model.Member) error {
	return db.Create(m).Error
}

// UpdateMember overwrites the editable fields of a member.
func UpdateMember(db *gorm.DB, id uint, in *model.Member) (*model.Member, error) {
	var m model.Member
	if err := db.First(&m, id).Error; err != nil {
		return nil, err
	}
	m.Name = in.Name
	m.Avatar = in.Avatar
	m.Sort = in.Sort
	return &m, db.Save(&m).Error
}

// DeleteMember removes a member unless it is referenced by a transaction.
func DeleteMember(db *gorm.DB, id uint) error {
	var n int64
	if err := db.Model(&model.Transaction{}).Where("member_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrInUse
	}
	return db.Delete(&model.Member{}, id).Error
}
