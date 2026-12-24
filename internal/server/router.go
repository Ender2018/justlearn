package server

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"justlearn/internal/store"
)

type Config struct {
	WebDistDir string
	DataDir    string
	Store      store.NoteStore
}

// NewRouter builds the Gin engine serving static data, SPA assets, and REST APIs.
func NewRouter(cfg Config) *gin.Engine {
	r := gin.Default()

	// Disable aggressive caching for local preview / JSON data and SPA entry HTML
	r.Use(func(c *gin.Context) {
		p := c.Request.URL.Path
		if (len(p) >= 5 && p[:5] == "/data") || p == "/" || p == "/index.html" {
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		}
		c.Next()
	})

	// Serve static data/ directory directly so Phase 1~2 static mode and Phase 3 share identical URLs
	r.Static("/data", cfg.DataDir)

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "phase": "mvp"})
		})
		api.GET("/notes", func(c *gin.Context) {
			idx, err := cfg.Store.List(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, idx)
		})
		api.GET("/notes/:slug", func(c *gin.Context) {
			note, err := cfg.Store.Get(c.Request.Context(), c.Param("slug"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, note)
		})

		// Phase 3 reserved endpoints (online URL generation & section-level GPT refinement)
		api.POST("/notes/generate", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "Phase 3 feature: online GPT generation not enabled yet"})
		})
		api.POST("/notes/:slug/refine", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "Phase 3 feature: AI chat refinement not enabled yet"})
		})
	}

	// Serve built Vue 3 SPA from web/dist if present
	if cfg.WebDistDir != "" {
		if _, err := os.Stat(filepath.Join(cfg.WebDistDir, "index.html")); err == nil {
			r.Static("/assets", filepath.Join(cfg.WebDistDir, "assets"))
			r.NoRoute(func(c *gin.Context) {
				reqPath := filepath.Join(cfg.WebDistDir, filepath.Clean(c.Request.URL.Path))
				if info, err := os.Stat(reqPath); err == nil && !info.IsDir() {
					c.File(reqPath)
					return
				}
				c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
				c.File(filepath.Join(cfg.WebDistDir, "index.html"))
			})
		}
	}

	return r
}
