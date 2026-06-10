package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/service"
)

// TagHandler exposes tag list/create/delete.
type TagHandler struct{ db *gorm.DB }

// NewTagHandler constructs a TagHandler.
func NewTagHandler(db *gorm.DB) *TagHandler { return &TagHandler{db: db} }

// List returns all tags.
func (h *TagHandler) List(c *gin.Context) {
	tags, err := service.ListTags(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, tags)
}

// Create inserts a tag (idempotent on name).
func (h *TagHandler) Create(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		fail(c, http.StatusBadRequest, "标签名必填")
		return
	}
	t, err := service.CreateTag(h.db, req.Name)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, t)
}

// Delete removes a tag.
func (h *TagHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteTag(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
