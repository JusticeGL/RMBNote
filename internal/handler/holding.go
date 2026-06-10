package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// HoldingHandler exposes investment-holding CRUD and price updates.
type HoldingHandler struct {
	db   *gorm.DB
	base string
}

// NewHoldingHandler constructs a HoldingHandler.
func NewHoldingHandler(db *gorm.DB, base string) *HoldingHandler {
	return &HoldingHandler{db: db, base: base}
}

// List returns holdings with valuation, optionally filtered by ?accountId=.
func (h *HoldingHandler) List(c *gin.Context) {
	views, err := service.ListHoldings(h.db, h.base, today(), queryUint(c, "accountId"))
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, views)
}

// Create inserts a holding.
func (h *HoldingHandler) Create(c *gin.Context) {
	var hd model.Holding
	if err := c.ShouldBindJSON(&hd); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if hd.AccountID == 0 || hd.Name == "" {
		fail(c, http.StatusBadRequest, "账户与名称必填")
		return
	}
	if err := service.CreateHolding(h.db, &hd); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, hd)
}

// Update overwrites a holding.
func (h *HoldingHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var in model.Holding
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	hd, err := service.UpdateHolding(h.db, id, &in)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, hd)
}

// UpdatePrice sets just the current price (minor units, holding currency).
func (h *HoldingHandler) UpdatePrice(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var req struct {
		CurrentPrice int64 `json:"currentPrice"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	hd, err := service.UpdateHoldingPrice(h.db, id, req.CurrentPrice)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, hd)
}

// Delete removes a holding.
func (h *HoldingHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteHolding(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
