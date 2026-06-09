package server

import (
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"moneynote/web"
)

// mountStatic serves the embedded SPA with history-mode fallback to index.html.
func mountStatic(r *gin.Engine) {
	dist, err := web.Dist()
	if err != nil {
		return
	}
	r.NoRoute(func(c *gin.Context) {
		reqPath := strings.TrimPrefix(c.Request.URL.Path, "/")

		// Unmatched API routes must return JSON, not the SPA shell.
		if strings.HasPrefix(reqPath, "api/") {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "未找到该接口"})
			return
		}
		if reqPath == "" {
			reqPath = "index.html"
		}

		data, err := fs.ReadFile(dist, reqPath)
		if err != nil {
			serveIndex(c, dist)
			return
		}
		c.Data(http.StatusOK, contentType(reqPath), data)
	})
}

func serveIndex(c *gin.Context, dist fs.FS) {
	data, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "前端资源缺失"})
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

func contentType(name string) string {
	if ct := mime.TypeByExtension(filepath.Ext(name)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
