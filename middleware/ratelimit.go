package middleware

import (
	"context"
	"net/http"
	"time"

	"doctor-pdf/backend/config"
	"github.com/gin-gonic/gin"
)

// RateLimit implements a simple Fixed Window rate limiter using Redis
func RateLimit(maxRequests int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		// If redis isn't configured, bypass
		if userID == "" || config.RedisClient == nil {
			c.Next()
			return
		}

		key := "ratelimit:" + userID
		ctx := context.Background()

		count, err := config.RedisClient.Incr(ctx, key).Result()
		if err != nil {
			c.Next() // fail open
			return
		}

		if count == 1 {
			config.RedisClient.Expire(ctx, key, window)
		}

		if count > maxRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded. Please try again later."})
			c.Abort()
			return
		}

		c.Next()
	}
}
