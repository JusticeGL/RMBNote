package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// RecurringHandler exposes recurring-transaction management.
type RecurringHandler struct {
	db   *gorm.DB
	base string
}

// NewRecurringHandler constructs a RecurringHandler.
func NewRecurringHandler(db *gorm.DB, base string) *RecurringHandler {
	return &RecurringHandler{db: db, base: base}
}

type recurringRequest struct {
	Name       string                    `json:"name"`
	Freq       model.RecurringFreq       `json:"freq"`
	DayOfMonth int                       `json:"dayOfMonth"`
	Weekday    int                       `json:"weekday"`
	Enabled    bool                      `json:"enabled"`
	NextRun    string                    `json:"nextRun"`
	Template   service.RecurringTemplate `json:"template"`
}

func (r *recurringRequest) toModel() *model.Recurring {
	return &model.Recurring{
		Name:       r.Name,
		Freq:       r.Freq,
		DayOfMonth: r.DayOfMonth,
		Weekday:    r.Weekday,
		Enabled:    r.Enabled,
		NextRun:    r.NextRun,
	}
}

// List returns all recurring rules.
func (h *RecurringHandler) List(c *gin.Context) {
	views, err := service.ListRecurrings(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, views)
}

// Create stores a recurring rule.
func (h *RecurringHandler) Create(c *gin.Context) {
	var req recurringRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		fail(c, http.StatusBadRequest, "名称与规则必填")
		return
	}
	r, err := service.CreateRecurring(h.db, req.toModel(), req.Template, today())
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, r)
}

// Update overwrites a recurring rule.
func (h *RecurringHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var req recurringRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	r, err := service.UpdateRecurring(h.db, id, req.toModel(), req.Template, today())
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, r)
}

// Delete removes a recurring rule.
func (h *RecurringHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteRecurring(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
