package routes

import (
	"net/http"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getLists(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var lists []models.List
		if err := db.Find(&lists).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, lists)
	}
}

func getList(db *gorm.DB) gin.HandlerFunc {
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

func RegisterListRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	lists := rg.Group("/lists")

	lists.GET("", getLists(db))
	lists.GET("/:id", getList(db))
}
