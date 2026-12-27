// Package handlers berisi handler HTTP.
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/filemaster/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

// Health melaporkan status tiap dependency tanpa membocorkan detail error.
func Health(checks map[string]func(context.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		result, healthy := gin.H{}, true
		for name, check := range checks {
			result[name] = "up"
			if check(ctx) != nil {
				result[name], healthy = "down", false
			}
		}
		if !healthy {
			c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "data": result,
				"error": gin.H{"code": "UNHEALTHY", "message": "Layanan tidak siap."}})
			return
		}
		utils.OK(c, http.StatusOK, result)
	}
}
