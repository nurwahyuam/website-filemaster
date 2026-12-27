// Package routes merangkai middleware dan endpoint.
package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/filemaster/backend/internal/handlers"
	"github.com/filemaster/backend/internal/middleware"
	"github.com/filemaster/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func New(corsOrigin string, rdb *redis.Client, checks map[string]func(context.Context) error) (*gin.Engine, error) {
	r := gin.New()
	// Jangan percaya X-Forwarded-For sampai ada reverse proxy yang dikonfigurasi.
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	r.Use(gin.Logger(), middleware.Recovery(), middleware.RequestID(), middleware.CORS(corsOrigin))
	api := r.Group("/api/v1")
	api.GET("/health", handlers.Health(checks))
	api.Use(middleware.RateLimit(rdb, 120, time.Minute)) // berlaku untuk route setelah ini
	r.NoRoute(func(c *gin.Context) {
		utils.Fail(c, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan.")
	})
	return r, nil
}
