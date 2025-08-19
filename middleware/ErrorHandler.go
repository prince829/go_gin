package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CustomErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// log.Printf("Recover from panic %v", err);
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": err,
				})
			}
		}()
		// Continue with next handlers
		c.Next()
		if len(c.Errors) > 0 {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": c.Errors[0].Error(),
			})
		}
	}
}
