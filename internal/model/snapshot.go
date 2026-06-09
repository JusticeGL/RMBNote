package model

// NetSnapshot captures total net worth (in base currency minor units) on a
// given day, used to draw the net-worth trend curve.
type NetSnapshot struct {
	ID                   uint   `gorm:"primaryKey" json:"id"`
	Date                 string `gorm:"size:10;uniqueIndex" json:"date"` // yyyy-mm-dd
	TotalAssetsBase      int64  `json:"totalAssetsBase"`
	TotalLiabilitiesBase int64  `json:"totalLiabilitiesBase"`
	NetWorthBase         int64  `json:"netWorthBase"`
}
