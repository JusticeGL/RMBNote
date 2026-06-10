package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/service"
)

// BudgetHandler exposes monthly budget management.
type BudgetHandler struct {
	db   *gorm.DB
	base string
}

// NewBudgetHandler constructs a BudgetHandler.
func NewBudgetHandler(db *gorm.DB, base string) *BudgetHandler {
	return &BudgetHandler{db: db, base: base}
}

// List returns budgets with progress for ?period=yyyy-mm (default current).
func (h *BudgetHandler) List(c *gin.Context) {
	period := c.Query("period")
	if period == "" {
		period = today()[:7]
	}
	views, err := service.ListBudgets(h.db, period)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, views)
}

// Set upserts a budget. categoryId omitted/null sets the overall budget.
func (h *BudgetHandler) Set(c *gin.Context) {
	var req struct {
		Period     string `json:"period"`
		CategoryID *uint  `json:"categoryId"`
		Amount     int64  `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Period == "" {
		req.Period = today()[:7]
	}
	b, err := service.SetBudget(h.db, req.Period, req.CategoryID, req.Amount)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, b)
}

// Delete removes a budget by id.
func (h *BudgetHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteBudget(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
