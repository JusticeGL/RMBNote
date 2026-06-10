package server

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/config"
	"moneynote/internal/handler"
	"moneynote/internal/middleware"
	"moneynote/internal/service"
)

// New builds the Gin engine with API routes and the embedded SPA.
func New(cfg *config.Config, db *gorm.DB, auth *service.AuthService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	api.GET("/health", handler.Health)

	authHandler := handler.NewAuthHandler(auth)
	api.GET("/auth/status", authHandler.Status)
	api.POST("/auth/setup", authHandler.Setup)
	api.POST("/auth/login", authHandler.Login)

	protected := api.Group("")
	protected.Use(middleware.Auth(auth))
	protected.GET("/auth/me", authHandler.Me)
	protected.POST("/auth/pin", authHandler.ChangePIN)
	registerAPI(protected, db, cfg.BaseCurrency)

	mountStatic(r)
	return r
}
