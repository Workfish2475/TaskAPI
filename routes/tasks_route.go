package routes

import (
	"net/http"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var list models.List
		if err := db.First(&list, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "list not found"})
			return
		}

		c.JSON(http.StatusOK, list)
	}
}

func RegisterTaskRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	tasks := rg.Group("/tasks")

	tasks.GET("/:id", getTask(db))
}
