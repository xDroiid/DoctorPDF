package middleware

import (
	"net/http"

	"doctor-pdf/backend/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			for _, e := range c.Errors {
				logger.Log.Error("Request Error", zap.Error(e.Err))
			}
			
			// If no status is set by a handler, default to 500
			status := c.Writer.Status()
			if status == 200 { 
				status = http.StatusInternalServerError
			}
			
			c.JSON(status, gin.H{
				"error": "Internal Server Error",
			})
		}
	}
}
