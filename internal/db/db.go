package db

import (
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"moneynote/internal/config"
	"moneynote/internal/model"
)

// Open creates the data directory if needed, opens the SQLite database using
// the pure-Go driver, and applies recommended pragmas.
func Open(cfg *config.Config) (*gorm.DB, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, err
	}
	gdb, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	} {
		if err := gdb.Exec(pragma).Error; err != nil {
			return nil, err
		}
	}
	return gdb, nil
}

// Migrate runs GORM auto-migration for all models.
func Migrate(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		&model.Setting{},
		&model.Member{},
		&model.Currency{},
		&model.ExchangeRate{},
		&model.Account{},
		&model.Category{},
		&model.Tag{},
		&model.Transaction{},
		&model.Holding{},
		&model.NetSnapshot{},
		&model.Budget{},
		&model.Recurring{},
		&model.MemberCredential{},
	)
}
