// Package middleware berisi middleware HTTP.
package middleware

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/filemaster/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Request-ID", uuid.NewString())
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		utils.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.")
	})
}

// CORS hanya mengizinkan satu origin frontend.
func CORS(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Vary", "Origin")
		if c.GetHeader("Origin") == origin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

var incr = redis.NewScript(`local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n`)

// RateLimit membatasi request per IP (fixed window). Bila Redis bermasalah,
// request diteruskan dan kegagalannya dicatat.
func RateLimit(r *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		n, err := incr.Run(c.Request.Context(), r, []string{"rl:" + c.ClientIP()}, window.Milliseconds()).Int()
		if err != nil {
			log.Println("rate limit:", err)
		} else if n > limit {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			utils.Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi nanti.")
			return
		}
		c.Next()
	}
}
