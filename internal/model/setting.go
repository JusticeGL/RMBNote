package model

// Setting is a simple key/value store for app configuration such as the PIN
// hash and the persisted JWT secret.
type Setting struct {
	Key   string `gorm:"primaryKey;size:64" json:"key"`
	Value string `json:"value"`
}
