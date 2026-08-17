package http

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// FrontendHandler serves the built Vue app from web/dist when present.
// In dev, the frontend runs separately via Vite and proxies /api to the backend.
func NewFrontendHandler(distDir string) gin.HandlerFunc {
	abs := distDir
	if !filepath.IsAbs(abs) {
		if wd, err := os.Getwd(); err == nil {
			abs = filepath.Join(wd, abs)
		}
	}
	return func(c *gin.Context) {
		// Never serve frontend assets under /api.
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Next()
			return
		}
		indexPath := filepath.Join(abs, "index.html")
		if _, err := os.Stat(indexPath); err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		// If the URL path matches a real file, serve it directly.
		rel := strings.TrimPrefix(c.Request.URL.Path, "/")
		if rel == "" {
			rel = "index.html"
		}
		target := filepath.Join(abs, filepath.Clean(rel))
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			c.File(target)
			c.Abort()
			return
		}
		// SPA fallback for client-side routes.
		c.File(indexPath)
		c.Abort()
	}
}
