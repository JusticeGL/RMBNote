package server

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/handler"
)

// registerAPI mounts all authenticated REST routes onto the protected group.
func registerAPI(g *gin.RouterGroup, db *gorm.DB, base string) {
	members := handler.NewMemberHandler(db)
	g.GET("/members", members.List)
	g.POST("/members", members.Create)
	g.PUT("/members/:id", members.Update)
	g.DELETE("/members/:id", members.Delete)

	accounts := handler.NewAccountHandler(db, base)
	g.GET("/accounts", accounts.List)
	g.POST("/accounts", accounts.Create)
	g.PUT("/accounts/:id", accounts.Update)
	g.DELETE("/accounts/:id", accounts.Delete)

	categories := handler.NewCategoryHandler(db)
	g.GET("/categories", categories.List)
	g.POST("/categories", categories.Create)
	g.PUT("/categories/:id", categories.Update)
	g.DELETE("/categories/:id", categories.Delete)

	tags := handler.NewTagHandler(db)
	g.GET("/tags", tags.List)
	g.POST("/tags", tags.Create)
	g.DELETE("/tags/:id", tags.Delete)

	txns := handler.NewTransactionHandler(db, base)
	g.GET("/transactions", txns.List)
	g.POST("/transactions", txns.Create)
	g.PUT("/transactions/:id", txns.Update)
	g.DELETE("/transactions/:id", txns.Delete)

	currencies := handler.NewCurrencyHandler(db, base)
	g.GET("/currencies", currencies.ListCurrencies)
	g.POST("/currencies", currencies.UpsertCurrency)
	g.GET("/rates", currencies.ListRates)
	g.PUT("/rates", currencies.SetRate)

	holdings := handler.NewHoldingHandler(db, base)
	g.GET("/holdings", holdings.List)
	g.POST("/holdings", holdings.Create)
	g.PUT("/holdings/:id", holdings.Update)
	g.PUT("/holdings/:id/price", holdings.UpdatePrice)
	g.DELETE("/holdings/:id", holdings.Delete)

	reports := handler.NewReportHandler(db, base)
	g.GET("/reports/overview", reports.Overview)
	g.GET("/reports/trend", reports.Trend)
	g.GET("/reports/category", reports.Category)
	g.GET("/reports/networth", reports.NetWorth)

	budgets := handler.NewBudgetHandler(db, base)
	g.GET("/budgets", budgets.List)
	g.PUT("/budgets", budgets.Set)
	g.DELETE("/budgets/:id", budgets.Delete)

	recurrings := handler.NewRecurringHandler(db, base)
	g.GET("/recurrings", recurrings.List)
	g.POST("/recurrings", recurrings.Create)
	g.PUT("/recurrings/:id", recurrings.Update)
	g.DELETE("/recurrings/:id", recurrings.Delete)

	port := handler.NewPortHandler(db, base)
	g.GET("/export/transactions.csv", port.ExportCSV)
	g.POST("/import/transactions", port.ImportCSV)
	g.POST("/rates/refresh", port.RefreshRates)
}
