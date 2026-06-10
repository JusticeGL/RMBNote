package service

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"moneynote/internal/model"
)

// NetWorth summarises assets, liabilities and net worth in base-currency minor
// units on a given date.
type NetWorth struct {
	Date                 string `json:"date"`
	TotalAssetsBase      int64  `json:"totalAssetsBase"`
	TotalLiabilitiesBase int64  `json:"totalLiabilitiesBase"`
	NetWorthBase         int64  `json:"netWorthBase"`
}

// ComputeNetWorth converts every in-net-worth account balance and every holding
// market value to the base currency on the given date. Positive account
// balances count as assets, negative balances (e.g. credit cards in debt) count
// as liabilities, and holdings always count as assets.
func ComputeNetWorth(db *gorm.DB, base, date string) (NetWorth, error) {
	nw := NetWorth{Date: date}

	var accounts []model.Account
	if err := db.Where("in_net_worth = ? AND archived = ?", true, false).
		Find(&accounts).Error; err != nil {
		return nw, err
	}
	for _, a := range accounts {
		bBase, err := convertToBase(db, a.Balance, a.CurrencyCode, date, base)
		if err != nil {
			return nw, err
		}
		if bBase >= 0 {
			nw.TotalAssetsBase += bBase
		} else {
			nw.TotalLiabilitiesBase += -bBase
		}
	}

	// Holdings inside in-net-worth, non-archived accounts add to assets.
	var holdings []model.Holding
	if err := db.Raw(`
		SELECT h.* FROM holdings h
		JOIN accounts a ON a.id = h.account_id
		WHERE a.in_net_worth = 1 AND a.archived = 0`).Scan(&holdings).Error; err != nil {
		return nw, err
	}
	for _, h := range holdings {
		market := valueOf(h.Quantity, h.CurrentPrice)
		mBase, err := convertToBase(db, market, h.CurrencyCode, date, base)
		if err != nil {
			return nw, err
		}
		nw.TotalAssetsBase += mBase
	}

	nw.NetWorthBase = nw.TotalAssetsBase - nw.TotalLiabilitiesBase
	return nw, nil
}

// SnapshotNetWorth computes net worth for the date and upserts a daily snapshot.
func SnapshotNetWorth(db *gorm.DB, base, date string) (NetWorth, error) {
	nw, err := ComputeNetWorth(db, base, date)
	if err != nil {
		return nw, err
	}
	snap := model.NetSnapshot{
		Date:                 date,
		TotalAssetsBase:      nw.TotalAssetsBase,
		TotalLiabilitiesBase: nw.TotalLiabilitiesBase,
		NetWorthBase:         nw.NetWorthBase,
	}
	err = db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "date"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"total_assets_base", "total_liabilities_base", "net_worth_base",
		}),
	}).Create(&snap).Error
	return nw, err
}

// ListSnapshots returns net-worth snapshots within an inclusive date range.
func ListSnapshots(db *gorm.DB, from, to string) ([]model.NetSnapshot, error) {
	q := db.Order("date")
	if from != "" {
		q = q.Where("date >= ?", from)
	}
	if to != "" {
		q = q.Where("date <= ?", to)
	}
	var snaps []model.NetSnapshot
	err := q.Find(&snaps).Error
	return snaps, err
}
