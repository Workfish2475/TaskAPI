package routes

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func tokenAuthMiddleware() gin.HandlerFunc {
	expectedToken := os.Getenv("API_TOKEN")

	return func(c *gin.Context) {
		if expectedToken == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "auth not configured"})
			return
		}

		authHeader := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		providedToken := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
		if providedToken == "" ||
			subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		c.Next()
	}
}

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/api", tokenAuthMiddleware())

	RegisterTagRoutes(api, db)
	RegisterListRoutes(api, db)
	RegisterTaskRoutes(api, db)
	RegisterMetricsRoutes(api, db)
}
