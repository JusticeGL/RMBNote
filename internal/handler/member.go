package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// MemberHandler exposes member CRUD.
type MemberHandler struct{ db *gorm.DB }

// NewMemberHandler constructs a MemberHandler.
func NewMemberHandler(db *gorm.DB) *MemberHandler { return &MemberHandler{db: db} }

// List returns all members.
func (h *MemberHandler) List(c *gin.Context) {
	members, err := service.ListMembers(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, members)
}

// Create inserts a member.
func (h *MemberHandler) Create(c *gin.Context) {
	var m model.Member
	if err := c.ShouldBindJSON(&m); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := service.CreateMember(h.db, &m); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, m)
}

// Update overwrites a member.
func (h *MemberHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var in model.Member
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	m, err := service.UpdateMember(h.db, id, &in)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, m)
}

// Delete removes a member.
func (h *MemberHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteMember(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
