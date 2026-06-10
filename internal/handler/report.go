package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/service"
)

// ReportHandler exposes dashboard and analytics endpoints.
type ReportHandler struct {
	db   *gorm.DB
	base string
}

// NewReportHandler constructs a ReportHandler.
func NewReportHandler(db *gorm.DB, base string) *ReportHandler {
	return &ReportHandler{db: db, base: base}
}

// Overview returns net worth plus the current month's income/expense.
func (h *ReportHandler) Overview(c *gin.Context) {
	ov, err := service.GetOverview(h.db, h.base, today())
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, ov)
}

// Trend returns monthly income/expense buckets. Defaults to the last 6 months;
// override with ?from=yyyy-mm-dd&to=yyyy-mm-dd or ?months=N.
func (h *ReportHandler) Trend(c *gin.Context) {
	from, to := c.Query("from"), c.Query("to")
	if from == "" || to == "" {
		from, to = service.DefaultTrendRange(today(), queryInt(c, "months", 6))
	}
	flows, err := service.GetTrend(h.db, from, to)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, flows)
}

// Category returns a per-category breakdown. Defaults to the current month and
// expense kind; override with ?kind=income&from=&to=.
func (h *ReportHandler) Category(c *gin.Context) {
	kind := c.DefaultQuery("kind", "expense")
	from, to := c.Query("from"), c.Query("to")
	if from == "" || to == "" {
		t := today()
		from, to = t[:7]+"-01", t
	}
	slices, err := service.GetCategoryBreakdown(h.db, kind, from, to)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, slices)
}

// NetWorth returns the stored net-worth snapshot series. It first refreshes
// today's snapshot so the curve always ends at the current value.
func (h *ReportHandler) NetWorth(c *gin.Context) {
	if _, err := service.SnapshotNetWorth(h.db, h.base, today()); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	snaps, err := service.ListSnapshots(h.db, c.Query("from"), c.Query("to"))
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, snaps)
}
