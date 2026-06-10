package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"moneynote/internal/service"
)

// AuthHandler exposes PIN setup/login/change endpoints.
type AuthHandler struct {
	auth *service.AuthService
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type pinRequest struct {
	PIN string `json:"pin"`
}

type changePINRequest struct {
	OldPIN string `json:"oldPin"`
	NewPIN string `json:"newPin"`
}

// Status reports whether a PIN has been configured yet.
func (h *AuthHandler) Status(c *gin.Context) {
	configured, err := h.auth.IsConfigured()
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"configured": configured})
}

// Setup sets the initial PIN and returns a token.
func (h *AuthHandler) Setup(c *gin.Context) {
	var req pinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	res, err := h.auth.Setup(req.PIN)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"token": res.Token, "member": res.Member})
}

// Login verifies a PIN and returns a token plus the matched member (if any).
func (h *AuthHandler) Login(c *gin.Context) {
	var req pinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	res, err := h.auth.Login(req.PIN)
	if err != nil {
		status := http.StatusUnauthorized
		if errors.Is(err, service.ErrLocked) {
			status = http.StatusTooManyRequests
		}
		fail(c, status, err.Error())
		return
	}
	ok(c, gin.H{"token": res.Token, "member": res.Member})
}

// Me returns the member associated with the current token (null for family).
func (h *AuthHandler) Me(c *gin.Context) {
	var member *service.MemberInfo
	if v, exists := c.Get("memberId"); exists {
		m, err := h.auth.Member(v.(uint))
		if err != nil {
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		member = m
	}
	ok(c, gin.H{"member": member})
}

// ChangePIN updates the PIN after verifying the old one.
func (h *AuthHandler) ChangePIN(c *gin.Context) {
	var req changePINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.auth.ChangePIN(req.OldPIN, req.NewPIN); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"changed": true})
}
