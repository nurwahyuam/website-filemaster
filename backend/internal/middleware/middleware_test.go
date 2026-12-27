package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Butuh Redis: TEST_REDIS_ADDR=127.0.0.1:6379 go test ./...
func TestRateLimit(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR kosong")
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	rdb.Del(t.Context(), "rl:192.0.2.1")
	defer rdb.Del(t.Context(), "rl:192.0.2.1")

	r := gin.New()
	r.Use(RateLimit(rdb, 2, time.Minute))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for i, want := range []int{200, 200, 429} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil)) // RemoteAddr 192.0.2.1
		if w.Code != want {
			t.Fatalf("request %d: %d, harusnya %d", i+1, w.Code, want)
		}
	}
}
