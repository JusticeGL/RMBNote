package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"moneynote/internal/model"
)

const settingJWTSecret = "jwt_secret"

// GetSetting returns the value for key and whether it exists.
func GetSetting(db *gorm.DB, key string) (string, bool, error) {
	var s model.Setting
	err := db.First(&s, "key = ?", key).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return s.Value, true, nil
}

// SetSetting upserts a key/value pair.
func SetSetting(db *gorm.DB, key, value string) error {
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value"}),
	}).Create(&model.Setting{Key: key, Value: value}).Error
}

// ResolveJWTSecret returns the effective JWT secret. An explicit override is
// persisted and used; otherwise a stored secret is reused, or a new random one
// is generated and stored so tokens survive restarts.
func ResolveJWTSecret(db *gorm.DB, override string) (string, error) {
	if override != "" {
		if err := SetSetting(db, settingJWTSecret, override); err != nil {
			return "", err
		}
		return override, nil
	}
	if v, ok, err := GetSetting(db, settingJWTSecret); err != nil {
		return "", err
	} else if ok && v != "" {
		return v, nil
	}
	secret, err := randomHex(32)
	if err != nil {
		return "", err
	}
	if err := SetSetting(db, settingJWTSecret, secret); err != nil {
		return "", err
	}
	return secret, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
