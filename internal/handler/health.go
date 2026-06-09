package handler

import "github.com/gin-gonic/gin"

// Health is a liveness probe endpoint.
func Health(c *gin.Context) {
	ok(c, gin.H{"status": "ok"})
}
