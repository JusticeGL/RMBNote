package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// AccountHandler exposes account CRUD with base-currency balances.
type AccountHandler struct {
	db   *gorm.DB
	base string
}

// NewAccountHandler constructs an AccountHandler.
func NewAccountHandler(db *gorm.DB, base string) *AccountHandler {
	return &AccountHandler{db: db, base: base}
}

// List returns accounts; pass ?archived=1 to include archived ones.
func (h *AccountHandler) List(c *gin.Context) {
	includeArchived := c.Query("archived") == "1"
	views, err := service.ListAccounts(h.db, h.base, today(), includeArchived)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, views)
}

// Create inserts an account.
func (h *AccountHandler) Create(c *gin.Context) {
	var a model.Account
	if err := c.ShouldBindJSON(&a); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if a.Name == "" || a.Type == "" {
		fail(c, http.StatusBadRequest, "名称与类型必填")
		return
	}
	if err := service.CreateAccount(h.db, &a); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, a)
}

// Update overwrites an account.
func (h *AccountHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var in model.Account
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	a, err := service.UpdateAccount(h.db, id, &in)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, a)
}

// Delete removes an account.
func (h *AccountHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteAccount(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
