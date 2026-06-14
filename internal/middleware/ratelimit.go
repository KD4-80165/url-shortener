package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/KD4-80165/url-shortener/internal/cache"
	"github.com/KD4-80165/url-shortener/pkg/utils"
	"github.com/gin-gonic/gin"
)

func RateLimit(maxRequests int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("ratelimit:%s", c.ClientIP())
		count, err := cache.SetRateLimit(key, window)
		if err != nil {
			c.Next()
			return
		}
		if count > maxRequests {
			utils.Error(c, http.StatusTooManyRequests, "too many requests, slow down")
			c.Abort()
			return
		}
		c.Next()
	}
}
