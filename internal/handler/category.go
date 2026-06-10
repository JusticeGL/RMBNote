package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// CategoryHandler exposes category CRUD.
type CategoryHandler struct{ db *gorm.DB }

// NewCategoryHandler constructs a CategoryHandler.
func NewCategoryHandler(db *gorm.DB) *CategoryHandler { return &CategoryHandler{db: db} }

// List returns categories, optionally filtered by ?kind=income|expense.
func (h *CategoryHandler) List(c *gin.Context) {
	cats, err := service.ListCategories(h.db, c.Query("kind"))
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, cats)
}

// Create inserts a category.
func (h *CategoryHandler) Create(c *gin.Context) {
	var cat model.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if cat.Name == "" || (cat.Kind != model.CategoryIncome && cat.Kind != model.CategoryExpense) {
		fail(c, http.StatusBadRequest, "名称与收支类型必填")
		return
	}
	if err := service.CreateCategory(h.db, &cat); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, cat)
}

// Update overwrites a category.
func (h *CategoryHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var in model.Category
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	cat, err := service.UpdateCategory(h.db, id, &in)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, cat)
}

// Delete removes a category.
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteCategory(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
