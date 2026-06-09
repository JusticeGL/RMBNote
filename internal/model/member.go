package model

import "time"

// Member is a family member who can be attributed to a transaction.
type Member struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Avatar    string    `json:"avatar"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"createdAt"`
}
