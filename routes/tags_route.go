package routes

import (
	"net/http"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func createTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tag models.Tag
		if err := c.ShouldBindJSON(&tag); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Create(&tag).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, tag)
	}
}

func getTags(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tags []models.Tag
		if err := db.Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, tags)
	}
}

func getTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var tag models.Tag
		if err := db.First(&tag, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
			return
		}

		c.JSON(http.StatusOK, tag)
	}
}

func RegisterTagRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	tags := rg.Group("/tags")

	tags.GET("", getTags(db))
	tags.GET("/:id", getTag(db))

	tags.POST("", createTag(db))
}
