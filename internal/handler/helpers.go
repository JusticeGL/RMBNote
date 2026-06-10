package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// today returns the current date as yyyy-mm-dd in local time.
func today() string {
	return time.Now().Format("2006-01-02")
}

// idParam parses the :id route parameter as a uint, writing a 400 on failure.
func idParam(c *gin.Context) (uint, bool) {
	v, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "无效的 ID")
		return 0, false
	}
	return uint(v), true
}

// queryUint parses a uint query parameter, returning 0 when absent/invalid.
func queryUint(c *gin.Context, key string) uint {
	v, _ := strconv.ParseUint(c.Query(key), 10, 64)
	return uint(v)
}

// queryInt parses an int query parameter, returning def when absent/invalid.
func queryInt(c *gin.Context, key string, def int) int {
	if s := c.Query(key); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return def
}
