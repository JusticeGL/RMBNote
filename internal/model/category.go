package model

// CategoryKind distinguishes income vs expense categories.
type CategoryKind string

const (
	CategoryIncome  CategoryKind = "income"
	CategoryExpense CategoryKind = "expense"
)

// Category is a (possibly nested) classification for transactions.
type Category struct {
	ID       uint         `gorm:"primaryKey" json:"id"`
	Name     string       `gorm:"not null" json:"name"`
	Kind     CategoryKind `gorm:"size:10;not null" json:"kind"`
	ParentID *uint        `json:"parentId"`
	Icon     string       `json:"icon"`
	Sort     int          `json:"sort"`
}

// Tag is a free-form label attachable to transactions (e.g. 报销, 出差).
type Tag struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"not null;unique" json:"name"`
}
