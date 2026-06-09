package handler

import "github.com/gin-gonic/gin"

// ok writes a success envelope.
func ok(c *gin.Context, data any) {
	c.JSON(200, gin.H{"success": true, "data": data})
}

// fail writes an error envelope with the given HTTP status.
func fail(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"success": false, "error": msg})
}
