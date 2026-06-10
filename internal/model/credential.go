package model

// MemberCredential maps a login PIN (bcrypt-hashed) to a family member, so each
// person can unlock with their own PIN and have new entries automatically
// attributed to them. A family/master PIN (in the Setting table) still works
// for unattributed full access.
type MemberCredential struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	MemberID uint   `gorm:"uniqueIndex" json:"memberId"`
	PINHash  string `json:"-"`
}
